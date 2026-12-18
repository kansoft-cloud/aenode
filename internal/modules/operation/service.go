package operation

import (
	"context"

	"github.com/kansoft-cloud/aenode/internal/modules/iopoint"
	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

type Service struct {
	repo       Repository
	pointStore *iopoint.RuntimeStore
}

func NewService(repo Repository, pointStore *iopoint.RuntimeStore) *Service {
	return &Service{
		repo:       repo,
		pointStore: pointStore,
	}
}

func (s *Service) ListOperations(ctx context.Context, zoneID, search, cursor string, limit int) ([]*OperationDeviceItem, response.CursorMeta, error) {
	if limit <= 0 {
		limit = response.DefaultCursorLimit
	}
	rawDevices, err := s.repo.ListOperationDevices(ctx, zoneID, search, cursor, limit)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}
	devices, meta := response.SliceCursor(rawDevices, limit, func(d *OperationDeviceItem) string {
		return response.FormatOrderCursor(d.DisplayOrder, d.ID)
	})
	if len(devices) == 0 {
		return devices, meta, nil
	}

	devIDs := make([]string, len(devices))
	for i, d := range devices {
		devIDs[i] = d.ID
	}

	pointsByDev, err := s.repo.ListPointsByDeviceIDs(ctx, devIDs)
	if err != nil {
		return nil, response.CursorMeta{}, err
	}

	for _, d := range devices {
		// Update real-time value for primary control
		if d.PrimaryControl != nil && s.pointStore != nil {
			if st, ok := s.pointStore.GetState(d.PrimaryControl.ID); ok {
				d.PrimaryControl.Value = st.Value
				d.PrimaryControl.ReportedAt = st.ReportedAt
			}
		}

		// Update real-time value for primary state
		if d.PrimaryState != nil && s.pointStore != nil {
			if st, ok := s.pointStore.GetState(d.PrimaryState.ID); ok {
				d.PrimaryState.Value = st.Value
				d.PrimaryState.ReportedAt = st.ReportedAt
			}
		}

		// Attach non-primary points
		allPts := pointsByDev[d.ID]
		otherPts := make([]*PointRef, 0, len(allPts))
		ctrlID := ""
		if d.PrimaryControl != nil {
			ctrlID = d.PrimaryControl.ID
		}
		stateID := ""
		if d.PrimaryState != nil {
			stateID = d.PrimaryState.ID
		}

		for _, p := range allPts {
			if p.ID == ctrlID || p.ID == stateID {
				continue
			}
			if s.pointStore != nil {
				if st, ok := s.pointStore.GetState(p.ID); ok {
					p.Value = st.Value
					p.ReportedAt = st.ReportedAt
				}
			}
			otherPts = append(otherPts, p)
		}
		d.OtherPoints = otherPts
	}

	return devices, meta, nil
}
