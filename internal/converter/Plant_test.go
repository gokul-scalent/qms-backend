package converter

import (
	"database/sql"
	"reflect"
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
				PlantName: "Pune", AddressLine1: "Plot 1", AddressLine2: "MIDC",
				CountryID: 1, StateID: 2, CityID: 3, Pincode: "411001", Status: "ACTIVE",
			},
			want: entity.Plant{
				PlantName: "Pune", AddressLine1: "Plot 1", AddressLine2: "MIDC",
				CountryID: 1, StateID: 2, CityID: 3, Pincode: "411001", Status: "ACTIVE",
			},
		},
		{
			name: "whitespace trimmed on every string field",
			in: coreAPIModel.PlantRequest{
				PlantName: "\tPune\n", AddressLine1: " Plot 1 ", AddressLine2: " MIDC ",
				CountryID: 1, StateID: 2, CityID: 3, Pincode: " 41100 ", Status: " ACTIVE ",
			},
			want: entity.Plant{
				PlantName: "Pune", AddressLine1: "Plot 1", AddressLine2: "MIDC",
				CountryID: 1, StateID: 2, CityID: 3, Pincode: "41100", Status: "ACTIVE",
			},
		},
		{
			name: "optional fields empty",
			in:   coreAPIModel.PlantRequest{PlantName: "Chennai", CountryID: 1, StateID: 2, CityID: 3},
			want: entity.Plant{PlantName: "Chennai", CountryID: 1, StateID: 2, CityID: 3},
		},
		{
			name: "whitespace-only optional fields become empty",
			in:   coreAPIModel.PlantRequest{PlantName: "X", AddressLine1: "   ", AddressLine2: " \t "},
			want: entity.Plant{PlantName: "X"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := tt.in
			got := PlantAPIToPlantEntity(&in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
			if got.ID != 0 {
				t.Fatalf("ID must not be set from the request, got %d", got.ID)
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
			name: "all fields mapped, id exposed",
			in: entity.Plant{
				ID: 42, PlantName: "Pune", AddressLine1: "Plot 1", AddressLine2: "MIDC",
				CountryID: 1, CountryName: "India", StateID: 2, StateName: "Maharashtra",
				CityID: 3, CityName: "Pune", Pincode: "411001", Status: "ACTIVE",
				CreatedAt: created, UpdatedAt: &updated,
			},
			want: coreAPIModel.PlantResponse{
				ID: 42, PlantName: "Pune", AddressLine1: "Plot 1", AddressLine2: "MIDC",
				CountryID: 1, CountryName: "India", StateID: 2, StateName: "Maharashtra",
				CityID: 3, CityName: "Pune", Pincode: "411001", Status: "ACTIVE",
				CreatedAt: created, UpdatedAt: &updated,
			},
		},
		{
			name: "never updated keeps updatedAt nil",
			in:   entity.Plant{ID: 1, CreatedAt: created},
			want: coreAPIModel.PlantResponse{ID: 1, CreatedAt: created},
		},
		{
			name: "zero entity maps to zero response",
			in:   entity.Plant{},
			want: coreAPIModel.PlantResponse{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PlantEntityToPlantAPIModelResponse(tt.in); !reflect.DeepEqual(got, tt.want) {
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
				ID: 7, PlantName: "Pune", AddressLine1: ns("Plot 1"), AddressLine2: ns("MIDC"),
				CountryID: 1, CountryName: "India", StateID: 2, StateName: "Maharashtra",
				CityID: 3, CityName: "Pune", Pincode: ns("411001"), Status: "ACTIVE",
				CreatedAt: created, UpdatedAt: sql.NullTime{Time: updated, Valid: true},
			},
			want: entity.Plant{
				ID: 7, PlantName: "Pune", AddressLine1: "Plot 1", AddressLine2: "MIDC",
				CountryID: 1, CountryName: "India", StateID: 2, StateName: "Maharashtra",
				CityID: 3, CityName: "Pune", Pincode: "411001", Status: "ACTIVE",
				CreatedAt: created, UpdatedAt: &updated,
			},
		},
		{
			name: "NULL columns map to empty strings and a nil updatedAt",
			in: model.Plant{
				ID: 8, PlantName: "Chennai", CountryID: 1, StateID: 2, CityID: 3,
				Status: "INACTIVE", CreatedAt: created,
			},
			want: entity.Plant{
				ID: 8, PlantName: "Chennai", CountryID: 1, StateID: 2, CityID: 3,
				Status: "INACTIVE", CreatedAt: created,
			},
		},
		{
			name: "padded values trimmed",
			in: model.Plant{
				PlantName: " X ", AddressLine1: ns(" a "), AddressLine2: ns(" b "),
				CountryName: " c ", StateName: " s ", CityName: " ci ", Pincode: ns(" 1 "), Status: " ACTIVE ",
			},
			want: entity.Plant{
				PlantName: "X", AddressLine1: "a", AddressLine2: "b",
				CountryName: "c", StateName: "s", CityName: "ci", Pincode: "1", Status: "ACTIVE",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PlantModelToPlantEntity(tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
