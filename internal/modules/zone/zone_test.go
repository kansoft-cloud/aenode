package zone_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"

	"github.com/kansoft-cloud/aenode/internal/database"
	"github.com/kansoft-cloud/aenode/internal/modules/zone"
	_ "modernc.org/sqlite"
)

func setupZoneTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := database.RunMigrations(db); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	return db
}

func TestZoneHierarchyAndOrder(t *testing.T) {
	db := setupZoneTestDB(t)
	defer db.Close()

	svc := zone.NewService(zone.NewRepository(db))
	ctx := context.Background()

	z1, err := svc.CreateZone(ctx, zone.CreateZoneInput{Name: "Building A"})
	if err != nil {
		t.Fatalf("create z1: %v", err)
	}
	z2, err := svc.CreateZone(ctx, zone.CreateZoneInput{Name: "Floor 1", ParentID: &z1.ID})
	if err != nil {
		t.Fatalf("create z2: %v", err)
	}
	z3, err := svc.CreateZone(ctx, zone.CreateZoneInput{Name: "Building B"})
	if err != nil {
		t.Fatalf("create z3: %v", err)
	}

	roots, meta, err := svc.ListZones(ctx, "", 1, "", "", "root")
	if err != nil {
		t.Fatalf("list roots page 1: %v", err)
	}
	if len(roots) != 1 || roots[0].ID != z1.ID || roots[0].ChildCount != 1 || !meta.HasMore {
		t.Fatalf("unexpected page 1 roots: %+v meta=%+v", roots, meta)
	}

	roots2, meta2, err := svc.ListZones(ctx, meta.NextCursor, 1, "", "", "root")
	if err != nil {
		t.Fatalf("list roots page 2: %v", err)
	}
	if len(roots2) != 1 || roots2[0].ID != z3.ID || meta2.HasMore {
		t.Fatalf("unexpected page 2 roots: %+v meta=%+v", roots2, meta2)
	}

	children, _, err := svc.ListZones(ctx, "", 50, "", "", z1.ID)
	if err != nil {
		t.Fatalf("list children: %v", err)
	}
	if len(children) != 1 || children[0].ID != z2.ID {
		t.Fatalf("unexpected children: %+v", children)
	}

	// Cycle check: z1 under z2 while z2 is under z1 must fail
	err = svc.UpdateZoneOrder(ctx, []zone.ZoneOrderInputItem{
		{ID: z2.ID, ParentID: &z1.ID},
		{ID: z1.ID, ParentID: &z2.ID},
		{ID: z3.ID, ParentID: nil},
	})
	if !errors.Is(err, zone.ErrCycleDetected) {
		t.Fatalf("expected ErrCycleDetected, got %v", err)
	}

	// Valid reorder + reparent: z3 first, then z1, with z2 moved under z3
	err = svc.UpdateZoneOrder(ctx, []zone.ZoneOrderInputItem{
		{ID: z3.ID, ParentID: nil},
		{ID: z2.ID, ParentID: &z3.ID},
		{ID: z1.ID, ParentID: nil},
	})
	if err != nil {
		t.Fatalf("update zone order: %v", err)
	}

	all, err := svc.ListZoneOrder(ctx, "")
	if err != nil {
		t.Fatalf("list zone order: %v", err)
	}
	if len(all) != 3 || all[0].ID != z3.ID || all[1].ID != z2.ID || all[2].ID != z1.ID {
		t.Fatalf("unexpected order: %+v", all)
	}
	if all[1].ParentID == nil || *all[1].ParentID != z3.ID {
		t.Fatalf("expected z2 parent to be z3, got %v", all[1].ParentID)
	}

	rootOrder, err := svc.ListZoneOrder(ctx, "root")
	if err != nil {
		t.Fatalf("list root order: %v", err)
	}
	if len(rootOrder) != 2 || rootOrder[0].ID != z3.ID || rootOrder[0].ChildCount != 1 || rootOrder[1].ID != z1.ID {
		t.Fatalf("unexpected root order: %+v", rootOrder)
	}

	z2Full, err := svc.GetZoneByID(ctx, z2.ID)
	if err != nil {
		t.Fatalf("get z2: %v", err)
	}
	if len(z2Full.Breadcrumbs) != 2 || z2Full.Breadcrumbs[0].ID != z3.ID || z2Full.Breadcrumbs[1].ID != z2.ID {
		t.Fatalf("unexpected breadcrumbs: %+v", z2Full.Breadcrumbs)
	}
}

func TestUpdateZoneClearWithNull(t *testing.T) {
	db := setupZoneTestDB(t)
	defer db.Close()

	svc := zone.NewService(zone.NewRepository(db))
	ctx := context.Background()

	zt, err := svc.CreateZoneType(ctx, zone.CreateZoneTypeInput{Name: "Indoor"})
	if err != nil {
		t.Fatalf("create zone type: %v", err)
	}
	parent, err := svc.CreateZone(ctx, zone.CreateZoneInput{Name: "House"})
	if err != nil {
		t.Fatalf("create parent: %v", err)
	}
	child, err := svc.CreateZone(ctx, zone.CreateZoneInput{
		Name:     "Room",
		TypeID:   &zt.ID,
		ParentID: &parent.ID,
	})
	if err != nil {
		t.Fatalf("create child: %v", err)
	}

	// Omitted fields must preserve existing values
	var omitInput zone.UpdateZoneInput
	if err := json.Unmarshal([]byte(`{"name":"Room 2"}`), &omitInput); err != nil {
		t.Fatalf("unmarshal omit: %v", err)
	}
	updated, err := svc.UpdateZone(ctx, child.ID, omitInput)
	if err != nil {
		t.Fatalf("update omit: %v", err)
	}
	if updated.TypeID == nil || *updated.TypeID != zt.ID || updated.ParentID == nil || *updated.ParentID != parent.ID {
		t.Fatalf("expected omitted fields preserved, got type=%v parent=%v", updated.TypeID, updated.ParentID)
	}

	// Explicit null must clear to nil in DB
	var clearInput zone.UpdateZoneInput
	if err := json.Unmarshal([]byte(`{"type_id":null,"parent_id":null}`), &clearInput); err != nil {
		t.Fatalf("unmarshal null: %v", err)
	}
	cleared, err := svc.UpdateZone(ctx, child.ID, clearInput)
	if err != nil {
		t.Fatalf("update clear: %v", err)
	}
	if cleared.TypeID != nil || cleared.ParentID != nil {
		t.Fatalf("expected type_id and parent_id nil, got type=%v parent=%v", cleared.TypeID, cleared.ParentID)
	}
}
