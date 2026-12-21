package cmd

import (
	"context"
	"testing"
	"time"

	v1 "github.com/equinor/radix-operator/pkg/apis/radix/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func daysAgo(days int) metav1.Time {
	return metav1.Time{Time: time.Now().Add(-time.Duration(days) * 24 * time.Hour)}
}

func radixJob(name string, created metav1.Time) v1.RadixJob {
	return v1.RadixJob{
		ObjectMeta: metav1.ObjectMeta{Name: name, CreationTimestamp: created},
		Status:     v1.RadixJobStatus{Created: &created},
	}
}

func radixDeployment(name string, activeFrom metav1.Time, lastUserMutation string) v1.RadixDeployment {
	rd := v1.RadixDeployment{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Status:     v1.RadixDeployStatus{ActiveFrom: activeFrom},
	}
	if lastUserMutation != "" {
		rd.Annotations = map[string]string{"radix.equinor.com/last-user-mutation": lastUserMutation}
	}
	return rd
}

func TestRrIsInactive(t *testing.T) {
	limit := 28 * 24 * time.Hour

	tests := map[string]struct {
		rrCreated      metav1.Time
		rds            []v1.RadixDeployment
		rjs            []v1.RadixJob
		expectInactive bool
	}{
		"rr newer than limit is active": {
			rrCreated:      daysAgo(3),
			expectInactive: false,
		},
		"no deployments and no jobs, old rr is inactive": {
			rrCreated:      daysAgo(100),
			expectInactive: true,
		},
		"no deployments, only an old failed job is inactive": {
			rrCreated:      daysAgo(100),
			rjs:            []v1.RadixJob{radixJob("old", daysAgo(90))},
			expectInactive: true,
		},
		"no deployments, recent job keeps rr active": {
			rrCreated:      daysAgo(100),
			rjs:            []v1.RadixJob{radixJob("old", daysAgo(90)), radixJob("recent", daysAgo(2))},
			expectInactive: false,
		},
		"old deployment and old job is inactive": {
			rrCreated:      daysAgo(100),
			rds:            []v1.RadixDeployment{radixDeployment("rd", daysAgo(60), "")},
			rjs:            []v1.RadixJob{radixJob("job", daysAgo(60))},
			expectInactive: true,
		},
		"recent deployment keeps rr active": {
			rrCreated:      daysAgo(100),
			rds:            []v1.RadixDeployment{radixDeployment("old", daysAgo(60), ""), radixDeployment("recent", daysAgo(5), "")},
			expectInactive: false,
		},
		"recent user mutation on old deployment keeps rr active": {
			rrCreated:      daysAgo(100),
			rds:            []v1.RadixDeployment{radixDeployment("rd", daysAgo(60), daysAgo(1).Format(time.RFC3339))},
			expectInactive: false,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := rrIsInactive(context.Background(), tt.rrCreated, tt.rds, tt.rjs, limit, "test")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.expectInactive {
				t.Errorf("rrIsInactive() = %v, want %v", got, tt.expectInactive)
			}
		})
	}
}

func TestRrIsInactive_InvalidUserMutationAnnotation(t *testing.T) {
	rds := []v1.RadixDeployment{radixDeployment("rd", daysAgo(60), "not-a-timestamp")}
	if _, err := rrIsInactive(context.Background(), daysAgo(100), rds, nil, 28*24*time.Hour, "test"); err == nil {
		t.Fatal("expected error for invalid last-user-mutation annotation")
	}
}
