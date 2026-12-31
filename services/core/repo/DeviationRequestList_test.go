package repo

import (
	"strings"
	"testing"

	"github.com/scalent.io/qms-backend/entity/filters"
	"github.com/scalent.io/qms-backend/model"
)

func TestBuildDeviationListQueries(t *testing.T) {
	tests := []struct {
		name         string
		filter       filters.ListFilter
		wantInList   []string
		wantNotInSQL []string
		wantArgs     int // list args
		wantCountArg int
	}{
		{
			name:         "no filter defaults to page 1 and default order",
			filter:       filters.ListFilter{},
			wantInList:   []string{"dr.deleted_at IS NULL", "ORDER BY dr.created_at DESC, dr.id DESC", "LIMIT ?,?", "EXISTS"},
			wantArgs:     3 + 3 + 2,
			wantCountArg: 3 + 3,
		},
		{
			name: "whitelisted filter and sort",
			filter: filters.ListFilter{Page: 3,
				Filters:    []filters.Filter{{Field: "Status", Condition: "eq", FilterValues: []string{"SUBMITTED"}}},
				SortOption: filters.SortOption{SortBy: "DeviationRequestNo", SortType: "asc"}},
			wantInList:   []string{"dr.status = ?", "ORDER BY dr.deviation_request_no asc, dr.id DESC"},
			wantArgs:     3 + 3 + 1 + 2,
			wantCountArg: 3 + 3 + 1,
		},
		{
			name: "unknown field and injected sort are ignored",
			filter: filters.ListFilter{
				Filters:    []filters.Filter{{Field: "x; DROP TABLE users", Condition: "eq", FilterValues: []string{"1"}}},
				SortOption: filters.SortOption{SortBy: "Status", SortType: "asc; DROP"}},
			wantInList:   []string{"ORDER BY dr.created_at DESC, dr.id DESC"},
			wantNotInSQL: []string{"DROP"},
			wantArgs:     3 + 3 + 2,
			wantCountArg: 3 + 3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := tt.filter
			list, listArgs, count, countArgs := buildDeviationListQueries(7, &f)
			for _, w := range tt.wantInList {
				if !strings.Contains(list, w) {
					t.Errorf("list query missing %q: %s", w, list)
				}
			}
			for _, w := range tt.wantNotInSQL {
				if strings.Contains(list, w) || strings.Contains(count, w) {
					t.Errorf("query contains %q", w)
				}
			}
			if len(listArgs) != tt.wantArgs || len(countArgs) != tt.wantCountArg {
				t.Errorf("args list=%d count=%d, want %d/%d", len(listArgs), len(countArgs), tt.wantArgs, tt.wantCountArg)
			}
			if got := strings.Count(list, "?"); got != len(listArgs) {
				t.Errorf("list placeholders %d != args %d", got, len(listArgs))
			}
			if got := strings.Count(count, "?"); got != len(countArgs) {
				t.Errorf("count placeholders %d != args %d", got, len(countArgs))
			}
			if !strings.HasPrefix(count, "SELECT COUNT(DISTINCT dr.id)") || strings.Contains(count, "LIMIT") {
				t.Errorf("bad count query: %s", count)
			}
		})
	}
}

func TestBuildDeviationListQueries_PageOffset(t *testing.T) {
	_, args, _, _ := buildDeviationListQueries(1, &filters.ListFilter{Page: 3})
	if off := args[len(args)-2].(int); off != 20 {
		t.Errorf("offset = %d, want 20", off)
	}
}

func TestDeviationListColumnNames(t *testing.T) {
	for _, want := range []string{"p.plant_name AS plant_name", "pr.product_name AS product_name", "bu.name AS bu_name"} {
		if !strings.Contains(deviationListSelect, want) {
			t.Errorf("list select missing %q", want)
		}
	}
	for _, bad := range []string{"p.name", "pr.name"} {
		if strings.Contains(deviationListSelect, bad) {
			t.Errorf("list select uses non-existent column %q", bad)
		}
	}
	want := map[string]string{"PlantName": "p.plant_name", "ProductName": "pr.product_name", "BuName": "bu.name"}
	for k, col := range want {
		if got := model.DeviationRequestModelMap[k].FieldName; got != col {
			t.Errorf("%s maps to %q, want %q", k, got, col)
		}
	}
}
