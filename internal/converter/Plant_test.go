package converter

import (
	"database/sql"
	"testing"
	"time"

	coreAPIModel "github.com/scalent.io/qms-backend/apimodel/core"
	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/model"
)

func TestPlantAPIToPlantEntity(t *testing.T) {
	tests := []struct {
		name string
		in   coreAPIModel.PlantRequest
		want entity.Plant
	}{
		{
			name: "all fields mapped unchanged",
			in: coreAPIModel.PlantRequest{
				PlantCode: "P01", PlantName: "Pune", Description: "desc", Address: "addr",
				Country: "India", State: "MH", City: "Pune", Pincode: "411001",
				ContactPerson: "A B", ContactEmail: "a@b.com", ContactNumber: "999", Status: "ACTIVE",
			},
			want: entity.Plant{
				PlantCode: "P01", PlantName: "Pune", Description: "desc", Address: "addr",
				Country: "India", State: "MH", City: "Pune", Pincode: "411001",
				ContactPerson: "A B", ContactEmail: "a@b.com", ContactNumber: "999", Status: "ACTIVE",
			},
		},
		{
			name: "whitespace trimmed on every field",
			in: coreAPIModel.PlantRequest{
				PlantCode: "  P01 ", PlantName: "\tPune\n", Description: " desc ", Address: " addr ",
				Country: " India ", State: " MH ", City: " Pune ", Pincode: " 411001 ",
				ContactPerson: " A B ", ContactEmail: " a@b.com ", ContactNumber: " 999 ", Status: " ACTIVE ",
			},
			want: entity.Plant{
				PlantCode: "P01", PlantName: "Pune", Description: "desc", Address: "addr",
				Country: "India", State: "MH", City: "Pune", Pincode: "411001",
				ContactPerson: "A B", ContactEmail: "a@b.com", ContactNumber: "999", Status: "ACTIVE",
			},
		},
		{
			name: "optional fields empty",
			in:   coreAPIModel.PlantRequest{PlantCode: "P02", PlantName: "Chennai"},
			want: entity.Plant{PlantCode: "P02", PlantName: "Chennai"},
		},
		{
			name: "whitespace-only optional fields become empty",
			in:   coreAPIModel.PlantRequest{PlantCode: "P03", PlantName: "X", Description: "   ", Address: " \t "},
			want: entity.Plant{PlantCode: "P03", PlantName: "X"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := tt.in
			got := PlantAPIToPlantEntity(&in)
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
			if got.ID != 0 || got.UUID != "" {
				t.Fatalf("ID and UUID must not be set from request, got %d %q", got.ID, got.UUID)
			}
		})
	}
}

func TestPlantEntityToPlantAPIModelResponse(t *testing.T) {
	created := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	updated := created.Add(time.Hour)
	tests := []struct {
		name string
		in   entity.Plant
		want coreAPIModel.PlantResponse
	}{
		{
			name: "all fields mapped, numeric id not exposed",
			in: entity.Plant{
				ID: 42, UUID: "u-1", PlantCode: "P01", PlantName: "Pune", Description: "desc",
				Address: "addr", Country: "India", State: "MH", City: "Pune", Pincode: "411001",
				ContactPerson: "A B", ContactEmail: "a@b.com", ContactNumber: "999", Status: "ACTIVE",
				CreatedAt: created, UpdatedAt: updated,
			},
			want: coreAPIModel.PlantResponse{
				UUID: "u-1", PlantCode: "P01", PlantName: "Pune", Description: "desc",
				Address: "addr", Country: "India", State: "MH", City: "Pune", Pincode: "411001",
				ContactPerson: "A B", ContactEmail: "a@b.com", ContactNumber: "999", Status: "ACTIVE",
				CreatedAt: created, UpdatedAt: updated,
			},
		},
		{
			name: "zero entity maps to zero response",
			in:   entity.Plant{},
			want: coreAPIModel.PlantResponse{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PlantEntityToPlantAPIModelResponse(tt.in); got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestPlantModelToPlantEntity(t *testing.T) {
	created := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	updated := created.Add(time.Hour)
	ns := func(s string) sql.NullString { return sql.NullString{String: s, Valid: true} }
	tests := []struct {
		name string
		in   model.Plant
		want entity.Plant
	}{
		{
			name: "all columns populated",
			in: model.Plant{
				ID: 7, UUID: "u-1", PlantCode: "P01", PlantName: "Pune", Description: ns("desc"),
				Address: ns("addr"), Country: ns("India"), State: ns("MH"), City: ns("Pune"),
				Pincode: ns("411001"), ContactPerson: ns("A B"), ContactEmail: ns("a@b.com"),
				ContactNumber: ns("999"), Status: "ACTIVE", CreatedAt: created, UpdatedAt: updated,
			},
			want: entity.Plant{
				ID: 7, UUID: "u-1", PlantCode: "P01", PlantName: "Pune", Description: "desc",
				Address: "addr", Country: "India", State: "MH", City: "Pune", Pincode: "411001",
				ContactPerson: "A B", ContactEmail: "a@b.com", ContactNumber: "999", Status: "ACTIVE",
				CreatedAt: created, UpdatedAt: updated,
			},
		},
		{
			name: "NULL columns map to empty strings",
			in: model.Plant{
				ID: 8, UUID: "u-2", PlantCode: "P02", PlantName: "Chennai", Status: "INACTIVE",
				CreatedAt: created, UpdatedAt: updated,
			},
			want: entity.Plant{
				ID: 8, UUID: "u-2", PlantCode: "P02", PlantName: "Chennai", Status: "INACTIVE",
				CreatedAt: created, UpdatedAt: updated,
			},
		},
		{
			name: "invalid NullString with stale value is treated as empty",
			in: model.Plant{
				PlantCode: "P03", PlantName: "X", Description: sql.NullString{String: "", Valid: false},
			},
			want: entity.Plant{PlantCode: "P03", PlantName: "X"},
		},
		{
			name: "padded values trimmed",
			in: model.Plant{
				UUID: " u-3 ", PlantCode: " P03 ", PlantName: " X ", Description: ns(" d "),
				Address: ns(" a "), Country: ns(" c "), State: ns(" s "), City: ns(" ci "),
				Pincode: ns(" 1 "), ContactPerson: ns(" p "), ContactEmail: ns(" e@x.com "),
				ContactNumber: ns(" 9 "), Status: " ACTIVE ",
			},
			want: entity.Plant{
				UUID: "u-3", PlantCode: "P03", PlantName: "X", Description: "d",
				Address: "a", Country: "c", State: "s", City: "ci",
				Pincode: "1", ContactPerson: "p", ContactEmail: "e@x.com",
				ContactNumber: "9", Status: "ACTIVE",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PlantModelToPlantEntity(tt.in); got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
