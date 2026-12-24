package automation

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/kansoft-cloud/aenode/internal/modules/activitylog"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
	"github.com/google/uuid"
)

type SceneActivityReader interface {
	GetLatestBySourceIDs(ctx context.Context, sourceType string, sourceIDs []string) (map[string]*activitylog.ActivityLog, error)
}

type SceneService struct {
	repo              SceneRepository
	runner            *SceneRunner
	activityReader    SceneActivityReader
	deviceResolver    DeviceResolver
	pointMetaResolver PointMetaResolver
}

func NewSceneService(repo SceneRepository, runner *SceneRunner) *SceneService {
	return &SceneService{
		repo:   repo,
		runner: runner,
	}
}

func (s *SceneService) SetConditionPointResolvers(dev DeviceResolver, pt PointMetaResolver) {
	s.deviceResolver = dev
	s.pointMetaResolver = pt
}

func (s *SceneService) SetActivityReader(r SceneActivityReader) {
	s.activityReader = r
}

func (s *SceneService) List(ctx context.Context) ([]*Scene, error) {
	scenes, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	s.hydrateProgress(ctx, scenes)
	return scenes, nil
}

func (s *SceneService) ListCursor(ctx context.Context, cursor string, limit int) ([]*Scene, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	scenes, err := s.repo.ListCursor(ctx, cursor, limit)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	items, meta := response.SliceCursor(scenes, limit, func(sc *Scene) string {
		return response.FormatOrderCursor(sc.DisplayOrder, sc.ID)
	})
	s.hydrateProgress(ctx, items)
	return items, meta, nil
}

func (s *SceneService) ListOrder(ctx context.Context) ([]*Scene, error) {
	scenes, err := s.repo.ListOrder(ctx)
	if err != nil {
		return nil, err
	}
	s.hydrateProgress(ctx, scenes)
	return scenes, nil
}

func (s *SceneService) UpdateOrder(ctx context.Context, sceneIDs []string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	return s.repo.UpdateOrder(ctx, sceneIDs, now)
}

func (s *SceneService) hydrateProgress(ctx context.Context, scenes []*Scene) {
	var missingIDs []string
	for _, sc := range scenes {
		if s.runner != nil {
			if running, paused, step, rem := s.runner.GetExecutionProgress(sc.ID); running {
				sc.IsRunning = true
				sc.IsPaused = paused
				sc.CurrentStep = step
				sc.RemainingSec = rem
			}
			if rs := s.runner.GetRunState(sc.ID); rs != nil {
				sc.LastRun = rs
				continue
			}
		}
		missingIDs = append(missingIDs, sc.ID)
	}

	if len(missingIDs) == 0 || s.activityReader == nil {
		return
	}

	latest, err := s.activityReader.GetLatestBySourceIDs(ctx, activitylog.SourceTypeScene, missingIDs)
	if err != nil || len(latest) == 0 {
		return
	}
	for _, sc := range scenes {
		if sc.LastRun != nil {
			continue
		}
		if log, ok := latest[sc.ID]; ok {
			sc.LastRun = sceneRunStateFromActivityLog(sc, log)
		}
	}
}

func sceneRunStateFromActivityLog(sc *Scene, log *activitylog.ActivityLog) *SceneRunState {
	if sc == nil || log == nil || log.Details == nil {
		return nil
	}
	if sc.UpdatedAt != "" && log.CreatedAt < sc.UpdatedAt {
		return nil
	}
	actions := log.Details.Actions
	if len(actions) != len(sc.Actions) {
		return nil
	}
	status := "completed"
	if log.Status == activitylog.StatusStopped {
		status = "stopped"
	} else if log.Status == activitylog.StatusFailed {
		status = "error"
	}
	steps := make([]SceneStepState, len(actions))
	lastExecuted := 0
	for idx, act := range actions {
		stepStatus := SceneStepPending
		switch act.Status {
		case activitylog.StatusSuccess:
			stepStatus = SceneStepSuccess
			lastExecuted = idx
		case activitylog.StatusFailed:
			stepStatus = SceneStepFailed
			lastExecuted = idx
		case activitylog.StatusStopped:
			stepStatus = SceneStepStopped
			lastExecuted = idx
		}
		steps[idx] = SceneStepState{
			Step:         idx,
			Status:       stepStatus,
			ErrorCode:    act.ErrorCode,
			ErrorMessage: act.ErrorMessage,
			TargetName:   act.TargetName,
		}
	}
	currentStep := len(actions)
	if status == "stopped" || status == "error" {
		currentStep = lastExecuted
	}
	return &SceneRunState{
		Status:      status,
		CurrentStep: currentStep,
		TotalSteps:  len(actions),
		FinishedAt:  log.CreatedAt,
		DurationMs:  log.DurationMs,
		Error:       log.ErrorMessage,
		Steps:       steps,
	}
}

type AvailableScenesFilter struct {
	AutomationID string
	SceneID      string
	ExcludeIDs   []string
	Search       string
	Cursor       string
	Limit        int
}

func (s *SceneService) ListAvailable(ctx context.Context, filter AvailableScenesFilter) ([]*Scene, response.CursorMeta, error) {
	scenes, err := s.repo.List(ctx)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	s.hydrateProgress(ctx, scenes)

	excluded := make(map[string]bool)
	for _, id := range filter.ExcludeIDs {
		id = strings.TrimSpace(id)
		if id != "" {
			excluded[id] = true
		}
	}

	if filter.AutomationID != "" {
		autoSceneIDs, err := s.repo.GetAutomationSceneIDs(ctx, filter.AutomationID)
		if err == nil {
			for _, id := range autoSceneIDs {
				excluded[id] = true
			}
		}
	}

	adj := make(map[string][]string)
	for _, sc := range scenes {
		for _, act := range sc.Actions {
			if strings.EqualFold(act.Type, ActionTypeRunScene) && act.TargetID != "" {
				adj[sc.ID] = append(adj[sc.ID], act.TargetID)
			}
		}
	}

	if filter.SceneID != "" {
		excluded[filter.SceneID] = true
		for _, sc := range scenes {
			if sc.ID == filter.SceneID {
				continue
			}
			if canReachScene(sc.ID, filter.SceneID, adj) {
				excluded[sc.ID] = true
			}
		}
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	search := strings.ToLower(strings.TrimSpace(filter.Search))
	available := make([]*Scene, 0, len(scenes))
	for _, sc := range scenes {
		if excluded[sc.ID] {
			continue
		}
		if filter.Cursor != "" && sc.ID >= filter.Cursor {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(sc.Name), search) {
			continue
		}
		available = append(available, sc)
		if len(available) > limit {
			break
		}
	}
	items, meta := response.SliceCursor(available, limit, func(sc *Scene) string { return sc.ID })
	return items, meta, nil
}

func canReachScene(start, target string, adj map[string][]string) bool {
	if start == target {
		return true
	}
	visited := make(map[string]bool)
	queue := []string{start}
	visited[start] = true

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, next := range adj[curr] {
			if next == target {
				return true
			}
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	return false
}

func (s *SceneService) GetByID(ctx context.Context, id string) (*Scene, error) {
	scene, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	s.hydrateProgress(ctx, []*Scene{scene})
	return scene, nil
}

func (s *SceneService) Create(ctx context.Context, input CreateSceneInput) (*Scene, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrSceneNameRequired
	}

	for _, act := range input.Actions {
		if err := ValidateAction(act); err != nil {
			return nil, err
		}
		if err := validateActionConditionOperators(ctx, s.deviceResolver, s.pointMetaResolver, act); err != nil {
			return nil, err
		}
	}

	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}

	now := time.Now().UTC().Format(time.RFC3339)
	resume := false
	if input.ResumeOnReboot != nil {
		resume = *input.ResumeOnReboot
	}
	delaySec := 60
	if input.ResumeDelaySec != nil && *input.ResumeDelaySec > 0 {
		delaySec = *input.ResumeDelaySec
	}

	displayOrder, err := s.repo.NextDisplayOrder(ctx)
	if err != nil {
		return nil, err
	}

	scene := &Scene{
		ID:             id.String(),
		Name:           name,
		Actions:        input.Actions,
		ResumeOnReboot: resume,
		ResumeDelaySec: delaySec,
		DisplayOrder:   displayOrder,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if scene.Actions == nil {
		scene.Actions = []Action{}
	}

	if err := s.repo.Create(ctx, scene); err != nil {
		return nil, err
	}
	return scene, nil
}

func (s *SceneService) Update(ctx context.Context, id string, input UpdateSceneInput) (*Scene, error) {
	if s.runner != nil && s.runner.IsRunning(id) {
		return nil, ErrSceneAlreadyRunning
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrSceneNameRequired
		}
		existing.Name = name
	}

	if input.Actions != nil {
		for _, act := range *input.Actions {
			if err := ValidateAction(act); err != nil {
				return nil, err
			}
			if err := validateActionConditionOperators(ctx, s.deviceResolver, s.pointMetaResolver, act); err != nil {
				return nil, err
			}
		}
		existing.Actions = *input.Actions
	}

	if input.ResumeOnReboot != nil {
		existing.ResumeOnReboot = *input.ResumeOnReboot
	}

	if input.ResumeDelaySec != nil && *input.ResumeDelaySec > 0 {
		existing.ResumeDelaySec = *input.ResumeDelaySec
	}

	existing.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}
	if input.Actions != nil && s.runner != nil {
		s.runner.ClearLastRun(id)
	}
	return existing, nil
}

func (s *SceneService) Delete(ctx context.Context, id string) error {
	referencingAutos, err := s.repo.FindAutomationsReferencingScene(ctx, id)
	if err != nil {
		return fmt.Errorf("check scene references: %w", err)
	}
	if len(referencingAutos) > 0 {
		return fmt.Errorf("%w: %s", ErrSceneInUse, strings.Join(referencingAutos, ", "))
	}

	if s.runner != nil && s.runner.IsRunning(id) {
		_ = s.runner.StopScene(ctx, id)
	}

	return s.repo.Delete(ctx, id)
}

func (s *SceneService) Trigger(ctx context.Context, id string) error {
	scene, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if s.runner == nil {
		return fmt.Errorf("scene runner is not initialized")
	}

	if s.runner.IsRunning(id) {
		return ErrSceneAlreadyRunning
	}

	// Run scene asynchronously in background so HTTP response returns immediately
	go func() {
		_ = s.runner.TriggerScene(context.Background(), scene, 0, ExecutionContext{
			AutomationID: "manual-scene-trigger",
			TriggeredAt:  time.Now(),
		})
	}()

	return nil
}

func (s *SceneService) Pause(ctx context.Context, id string) error {
	if s.runner == nil {
		return fmt.Errorf("scene runner is not initialized")
	}
	return s.runner.PauseScene(ctx, id)
}

func (s *SceneService) Resume(ctx context.Context, id string) error {
	if s.runner == nil {
		return fmt.Errorf("scene runner is not initialized")
	}
	return s.runner.ResumeScene(ctx, id)
}

func (s *SceneService) Stop(ctx context.Context, id string) error {
	if s.runner == nil {
		return fmt.Errorf("scene runner is not initialized")
	}
	return s.runner.StopScene(ctx, id)
}

func (s *SceneService) SkipStep(ctx context.Context, id string) error {
	if s.runner == nil {
		return fmt.Errorf("scene runner is not initialized")
	}
	return s.runner.SkipStep(ctx, id)
}

func (s *SceneService) Reset(ctx context.Context, id string) error {
	sc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if s.runner != nil && s.runner.IsRunning(id) {
		return ErrSceneAlreadyRunning
	}
	sc.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.repo.Update(ctx, sc); err != nil {
		return err
	}
	if s.runner != nil {
		s.runner.ResetLastRun(id)
	}
	return nil
}
