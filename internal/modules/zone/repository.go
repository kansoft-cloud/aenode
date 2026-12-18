package zone

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/kansoft-cloud/aenode/internal/platform/response"
)

var (
	ErrNotFound        = errors.New("record not found")
	ErrConflict        = errors.New("record already exists")
	ErrInvalidOrderIDs = errors.New("invalid zone order ids")
)

type Repository interface {
	ListZoneTypes(ctx context.Context, cursor string, limit int, search string) ([]*ZoneType, error)
	GetZoneTypeByID(ctx context.Context, id string) (*ZoneType, error)
	GetZoneTypeByName(ctx context.Context, name string) (*ZoneType, error)
	CreateZoneType(ctx context.Context, zt *ZoneType) error
	UpdateZoneType(ctx context.Context, zt *ZoneType) error
	DeleteZoneType(ctx context.Context, id string) error
	NextZoneTypeDisplayOrder(ctx context.Context) (int, error)
	UpdateZoneTypeOrder(ctx context.Context, ids []string, updatedAt string) error

	ListZones(ctx context.Context, cursor string, limit int, search, typeID, parentID string) ([]*Zone, error)
	GetZoneByID(ctx context.Context, id string) (*Zone, error)
	CreateZone(ctx context.Context, z *Zone) error
	UpdateZone(ctx context.Context, z *Zone) error
	DeleteZone(ctx context.Context, id string) error

	ListZoneOrder(ctx context.Context, parentID string) ([]*ZoneOrderItem, error)
	UpdateZoneOrder(ctx context.Context, items []ZoneOrderInputItem, updatedAt string) error

	ListAvailableParents(ctx context.Context, excludeID, search, cursor string, limit int) ([]*ParentZoneItem, error)
	IsDescendant(ctx context.Context, ancestorID, targetID string) (bool, error)
}

type sqlRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqlRepository{db: db}
}

// --- Zone Types ---


// --- Zones ---

func (r *sqlRepository) ListZones(ctx context.Context, cursor string, limit int, search, typeID, parentID string) ([]*Zone, error) {
	if limit < 1 || limit > response.MaxCursorLimit {
		limit = response.DefaultCursorLimit
	}

	whereClause := "1=1"
	var args []any
	if search = strings.TrimSpace(search); search != "" {
		whereClause += " AND (z.name LIKE ? OR z.description LIKE ?)"
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern)
	} else if parentID = strings.TrimSpace(parentID); parentID != "" {
		if parentID == "root" {
			whereClause += " AND z.parent_id IS NULL"
		} else {
			whereClause += " AND z.parent_id = ?"
			args = append(args, parentID)
		}
	}
	if typeID = strings.TrimSpace(typeID); typeID != "" {
		whereClause += " AND z.type_id = ?"
		args = append(args, typeID)
	}
	if cursor != "" {
		if order, id, ok := response.ParseOrderCursor(cursor); ok {
			whereClause += " AND (z.display_order > ? OR (z.display_order = ? AND z.id < ?))"
			args = append(args, order, order, id)
		} else {
			whereClause += " AND z.id < ?"
			args = append(args, cursor)
		}
	}

	query := fmt.Sprintf(`
		SELECT
			z.id, z.name, z.description, z.type_id, z.parent_id, z.display_order, z.metadata, z.created_at, z.updated_at,
			zt.name AS type_name,
			pz.name AS parent_name,
			(SELECT COUNT(*) FROM zones cz WHERE cz.parent_id = z.id) AS child_count,
			(SELECT COUNT(*) FROM devices d WHERE d.zone_id = z.id) AS device_count
		FROM zones z
		LEFT JOIN zone_types zt ON z.type_id = zt.id
		LEFT JOIN zones pz ON z.parent_id = pz.id
		WHERE %s
		ORDER BY z.display_order ASC, z.id DESC
		LIMIT ?
	`, whereClause)
	queryArgs := append(args, limit+1)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Zone
	for rows.Next() {
		var z Zone
		var typeName, parentName sql.NullString
		err := rows.Scan(
			&z.ID, &z.Name, &z.Description, &z.TypeID, &z.ParentID, &z.DisplayOrder, &z.Metadata, &z.CreatedAt, &z.UpdatedAt,
			&typeName, &parentName, &z.ChildCount, &z.DeviceCount,
		)
		if err != nil {
			return nil, err
		}

		if z.TypeID != nil && typeName.Valid {
			z.Type = &ZoneRelatedRef{
				ID:   *z.TypeID,
				Name: typeName.String,
			}
		}
		if z.ParentID != nil && parentName.Valid {
			z.Parent = &ZoneRelatedRef{
				ID:   *z.ParentID,
				Name: parentName.String,
			}
		}

		list = append(list, &z)
	}
	if list == nil {
		list = []*Zone{}
	}

	return list, rows.Err()
}

func (r *sqlRepository) GetZoneByID(ctx context.Context, id string) (*Zone, error) {
	query := `
		SELECT
			z.id, z.name, z.description, z.type_id, z.parent_id, z.display_order, z.metadata, z.created_at, z.updated_at,
			zt.name AS type_name,
			pz.name AS parent_name,
			(SELECT COUNT(*) FROM zones cz WHERE cz.parent_id = z.id) AS child_count,
			(SELECT COUNT(*) FROM devices d WHERE d.zone_id = z.id) AS device_count
		FROM zones z
		LEFT JOIN zone_types zt ON z.type_id = zt.id
		LEFT JOIN zones pz ON z.parent_id = pz.id
		WHERE z.id = ?
	`
	var z Zone
	var typeName, parentName sql.NullString
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&z.ID, &z.Name, &z.Description, &z.TypeID, &z.ParentID, &z.DisplayOrder, &z.Metadata, &z.CreatedAt, &z.UpdatedAt,
		&typeName, &parentName, &z.ChildCount, &z.DeviceCount,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if z.TypeID != nil && typeName.Valid {
		z.Type = &ZoneRelatedRef{
			ID:   *z.TypeID,
			Name: typeName.String,
		}
	}
	if z.ParentID != nil && parentName.Valid {
		z.Parent = &ZoneRelatedRef{
			ID:   *z.ParentID,
			Name: parentName.String,
		}
	}

	breadcrumbs, err := r.getZoneBreadcrumbs(ctx, z.ID)
	if err != nil {
		return nil, err
	}
	z.Breadcrumbs = breadcrumbs

	return &z, nil
}

func (r *sqlRepository) getZoneBreadcrumbs(ctx context.Context, id string) ([]ZoneRelatedRef, error) {
	query := `
		WITH RECURSIVE anc AS (
			SELECT id, name, parent_id, 0 AS depth FROM zones WHERE id = ?
			UNION ALL
			SELECT z.id, z.name, z.parent_id, anc.depth + 1
			FROM zones z
			JOIN anc ON z.id = anc.parent_id
			WHERE anc.depth < 32
		)
		SELECT id, name FROM anc ORDER BY depth DESC
	`
	rows, err := r.db.QueryContext(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ZoneRelatedRef
	for rows.Next() {
		var ref ZoneRelatedRef
		if err := rows.Scan(&ref.ID, &ref.Name); err != nil {
			return nil, err
		}
		out = append(out, ref)
	}
	return out, rows.Err()
}

func (r *sqlRepository) CreateZone(ctx context.Context, z *Zone) error {
	var nextOrder int
	if err := r.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(display_order), -1) + 1 FROM zones").Scan(&nextOrder); err != nil {
		return err
	}
	z.DisplayOrder = nextOrder
	query := `
		INSERT INTO zones (id, name, description, type_id, parent_id, display_order, metadata, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query, z.ID, z.Name, z.Description, z.TypeID, z.ParentID, z.DisplayOrder, z.Metadata, z.CreatedAt, z.UpdatedAt)
	return err
}

func (r *sqlRepository) UpdateZone(ctx context.Context, z *Zone) error {
	query := `
		UPDATE zones
		SET name = ?, description = ?, type_id = ?, parent_id = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.ExecContext(ctx, query, z.Name, z.Description, z.TypeID, z.ParentID, z.UpdatedAt, z.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *sqlRepository) DeleteZone(ctx context.Context, id string) error {
	query := `DELETE FROM zones WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *sqlRepository) ListZoneOrder(ctx context.Context, parentID string) ([]*ZoneOrderItem, error) {
	whereClause := "1=1"
	var args []any
	if parentID = strings.TrimSpace(parentID); parentID != "" {
		if parentID == "root" {
			whereClause = "z.parent_id IS NULL"
		} else {
			whereClause = "z.parent_id = ?"
			args = append(args, parentID)
		}
	}
	query := fmt.Sprintf(`
		SELECT
			z.id, z.name, z.type_id, z.parent_id, z.display_order,
			zt.name AS type_name,
			(SELECT COUNT(*) FROM zones cz WHERE cz.parent_id = z.id) AS child_count,
			(SELECT COUNT(*) FROM devices d WHERE d.zone_id = z.id) AS device_count
		FROM zones z
		LEFT JOIN zone_types zt ON z.type_id = zt.id
		WHERE %s
		ORDER BY z.display_order ASC, z.id DESC
	`, whereClause)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*ZoneOrderItem, 0)
	for rows.Next() {
		var item ZoneOrderItem
		var typeName sql.NullString
		if err := rows.Scan(
			&item.ID, &item.Name, &item.TypeID, &item.ParentID, &item.DisplayOrder,
			&typeName, &item.ChildCount, &item.DeviceCount,
		); err != nil {
			return nil, err
		}
		if item.TypeID != nil && typeName.Valid {
			item.Type = &ZoneRelatedRef{ID: *item.TypeID, Name: typeName.String}
		}
		list = append(list, &item)
	}
	return list, rows.Err()
}

func (r *sqlRepository) UpdateZoneOrder(ctx context.Context, items []ZoneOrderInputItem, updatedAt string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, "SELECT id, parent_id FROM zones ORDER BY display_order ASC, id DESC")
	if err != nil {
		return err
	}
	type existingRow struct {
		id       string
		parentID *string
	}
	existingOrder := make([]existingRow, 0)
	parentMap := make(map[string]string)
	existingSet := make(map[string]bool)
	for rows.Next() {
		var id string
		var pid sql.NullString
		if err := rows.Scan(&id, &pid); err != nil {
			rows.Close()
			return err
		}
		var pidPtr *string
		if pid.Valid && pid.String != "" {
			s := pid.String
			pidPtr = &s
			parentMap[id] = s
		}
		existingOrder = append(existingOrder, existingRow{id: id, parentID: pidPtr})
		existingSet[id] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	seen := make(map[string]bool, len(items))
	for _, it := range items {
		if it.ID == "" || seen[it.ID] || !existingSet[it.ID] {
			return ErrInvalidOrderIDs
		}
		seen[it.ID] = true
		if it.ParentID != nil && strings.TrimSpace(*it.ParentID) != "" {
			pid := strings.TrimSpace(*it.ParentID)
			if !existingSet[pid] {
				return ErrInvalidOrderIDs
			}
			parentMap[it.ID] = pid
		} else {
			delete(parentMap, it.ID)
		}
	}

	for id := range parentMap {
		cur := id
		for steps := 0; steps < len(existingSet); steps++ {
			next, ok := parentMap[cur]
			if !ok {
				break
			}
			if next == id {
				return ErrCycleDetected
			}
			cur = next
		}
	}

	stmt, err := tx.PrepareContext(ctx, "UPDATE zones SET parent_id = ?, display_order = ?, updated_at = ? WHERE id = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for idx, it := range items {
		var pid any
		if it.ParentID != nil && strings.TrimSpace(*it.ParentID) != "" {
			pid = strings.TrimSpace(*it.ParentID)
		}
		if _, err := stmt.ExecContext(ctx, pid, idx, updatedAt, it.ID); err != nil {
			return err
		}
	}

	nextOrder := len(items)
	for _, row := range existingOrder {
		if seen[row.id] {
			continue
		}
		var pid any
		if row.parentID != nil {
			pid = *row.parentID
		}
		if _, err := stmt.ExecContext(ctx, pid, nextOrder, updatedAt, row.id); err != nil {
			return err
		}
		nextOrder++
	}

	return tx.Commit()
}

func (r *sqlRepository) ListAvailableParents(ctx context.Context, excludeID, search, cursor string, limit int) ([]*ParentZoneItem, error) {
	if limit <= 0 || limit > response.MaxCursorLimit {
		limit = response.DefaultCursorLimit
	}

	var query string
	var args []any

	search = strings.TrimSpace(search)
	excludeID = strings.TrimSpace(excludeID)

	if excludeID == "" {
		where := "1=1"
		if search != "" {
			where += " AND name LIKE ?"
			args = append(args, "%"+search+"%")
		}
		if cursor != "" {
			where += " AND id < ?"
			args = append(args, cursor)
		}
		query = fmt.Sprintf(`SELECT id, name FROM zones WHERE %s ORDER BY id DESC LIMIT ?`, where)
		args = append(args, limit+1)
	} else {
		where := "id NOT IN (SELECT id FROM descendants)"
		args = append(args, excludeID)
		if search != "" {
			where += " AND name LIKE ?"
			args = append(args, "%"+search+"%")
		}
		if cursor != "" {
			where += " AND id < ?"
			args = append(args, cursor)
		}
		args = append(args, limit+1)

		query = fmt.Sprintf(`
			WITH RECURSIVE descendants(id) AS (
				SELECT id FROM zones WHERE id = ?
				UNION ALL
				SELECT z.id FROM zones z
				JOIN descendants d ON z.parent_id = d.id
			)
			SELECT id, name FROM zones
			WHERE %s
			ORDER BY id DESC
			LIMIT ?
		`, where)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*ParentZoneItem
	for rows.Next() {
		var item ParentZoneItem
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
			return nil, err
		}
		list = append(list, &item)
	}
	if list == nil {
		list = []*ParentZoneItem{}
	}

	return list, rows.Err()
}

func (r *sqlRepository) IsDescendant(ctx context.Context, ancestorID, targetID string) (bool, error) {
	if ancestorID == targetID {
		return true, nil
	}
	query := `
		WITH RECURSIVE descendants(id) AS (
			SELECT id FROM zones WHERE parent_id = ?
			UNION ALL
			SELECT z.id FROM zones z
			JOIN descendants d ON z.parent_id = d.id
		)
		SELECT COUNT(*) FROM descendants WHERE id = ?
	`
	var count int
	err := r.db.QueryRowContext(ctx, query, ancestorID, targetID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
