package go_tests

import (
	"context"
	"testing"

	"github.com/bpolina537/lab14/src/go/pkg/coordination"
	"github.com/bpolina537/lab14/src/go/pkg/models"
)

func TestStaticCoordinatorDistributesSourcesDeterministically(t *testing.T) {
	t.Parallel()
	sources := []models.Source{
		{City: "a", Location: "1", Parameter: "pm25"},
		{City: "b", Location: "2", Parameter: "pm10"},
		{City: "c", Location: "3", Parameter: "no2"},
		{City: "d", Location: "4", Parameter: "o3"},
	}

	firstShard, err := coordination.NewStaticCoordinator(0, 2).Assign(context.Background(), sources)
	if err != nil {
		t.Fatalf("assign first shard: %v", err)
	}
	secondShard, err := coordination.NewStaticCoordinator(1, 2).Assign(context.Background(), sources)
	if err != nil {
		t.Fatalf("assign second shard: %v", err)
	}

	if len(firstShard)+len(secondShard) != len(sources) {
		t.Fatalf("all sources must be assigned exactly once")
	}
	seen := map[string]bool{}
	for _, source := range append(firstShard, secondShard...) {
		if seen[source.Key()] {
			t.Fatalf("source assigned twice: %s", source.Key())
		}
		seen[source.Key()] = true
	}
}
