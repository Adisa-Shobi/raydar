package domain_test

import (
	"reflect"
	"testing"

	"github.com/shobi/raydar-backend/internal/domain"
)

func TestCandidateAppUserIDs(t *testing.T) {
	tests := []struct {
		name  string
		event domain.RevenueCatEvent
		want  []string
	}{
		{
			name:  "current then original then aliases, de-duplicated in order",
			event: domain.RevenueCatEvent{AppUserID: "a", OriginalAppUserID: "b", Aliases: []string{"a", "c", ""}},
			want:  []string{"a", "b", "c"},
		},
		{
			name:  "empty ids dropped",
			event: domain.RevenueCatEvent{AppUserID: "", OriginalAppUserID: "x"},
			want:  []string{"x"},
		},
		{
			name:  "no ids",
			event: domain.RevenueCatEvent{},
			want:  nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.event.CandidateAppUserIDs(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CandidateAppUserIDs() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAffectedAppUserIDs(t *testing.T) {
	tests := []struct {
		name  string
		event domain.RevenueCatEvent
		want  []string
	}{
		{
			name: "transfer fans out to both parties, de-duplicated",
			event: domain.RevenueCatEvent{
				Type:            domain.RCEventTransfer,
				AppUserID:       "current",
				TransferredFrom: []string{"from1", ""},
				TransferredTo:   []string{"to1", "from1"},
			},
			want: []string{"from1", "to1"},
		},
		{
			name: "redemption is routed like a transfer",
			event: domain.RevenueCatEvent{
				Type:          domain.RCEventPurchaseRedeem,
				TransferredTo: []string{"redeemer"},
			},
			want: []string{"redeemer"},
		},
		{
			name: "transfer with no parties falls back to candidate ids",
			event: domain.RevenueCatEvent{
				Type:      domain.RCEventTransfer,
				AppUserID: "fallback",
			},
			want: []string{"fallback"},
		},
		{
			name: "non-transfer event uses candidate ids",
			event: domain.RevenueCatEvent{
				Type:              "RENEWAL",
				AppUserID:         "a",
				OriginalAppUserID: "b",
			},
			want: []string{"a", "b"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.event.AffectedAppUserIDs(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AffectedAppUserIDs() = %v, want %v", got, tt.want)
			}
		})
	}
}
