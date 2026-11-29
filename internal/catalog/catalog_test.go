package catalog

import "testing"

func TestCatalogCountsAndDependencies(t *testing.T) {
	if got := len(ListServices()); got != 17 {
		t.Fatalf("expected 17 services, got %d", got)
	}
	if got := len(ListScenes()); got != 7 {
		t.Fatalf("expected 7 scenes, got %d", got)
	}

	ordered, err := ResolveOrder([]string{"temporal"})
	if err != nil {
		t.Fatalf("ResolveOrder(temporal) error = %v", err)
	}
	if len(ordered) != 2 || ordered[0].ID != "pgsql" || ordered[1].ID != "temporal" {
		t.Fatalf("unexpected dependency order: %+v", ordered)
	}

	sceneOrder, err := ResolveOrder([]string{"java-distributed"})
	if err != nil {
		t.Fatalf("ResolveOrder(java-distributed) error = %v", err)
	}
	if len(sceneOrder) != 3 || sceneOrder[0].ID != "mysql" {
		t.Fatalf("expected mysql first in java-distributed, got %+v", sceneOrder)
	}
}
