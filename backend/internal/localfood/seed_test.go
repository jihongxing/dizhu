package localfood

import "testing"

func TestDefaultCatalogIntegrity(t *testing.T) {
	catalog := DefaultCatalog()

	if len(catalog.Regions) == 0 {
		t.Fatal("expected at least one region")
	}
	if len(catalog.FoodItems) < 5 {
		t.Fatalf("expected at least 5 food items, got %d", len(catalog.FoodItems))
	}
	if len(catalog.Shops) < 5 {
		t.Fatalf("expected at least 5 shops, got %d", len(catalog.Shops))
	}
	if len(catalog.FoodShops) == 0 {
		t.Fatal("expected food-shop relations")
	}
	if len(catalog.Evidence) == 0 {
		t.Fatal("expected evidence records")
	}
	if len(catalog.DiscoveryLeads) == 0 {
		t.Fatal("expected discovery leads")
	}

	regions := make(map[int64]bool, len(catalog.Regions))
	for _, region := range catalog.Regions {
		if region.ID == 0 {
			t.Fatal("region id must not be zero")
		}
		regions[region.ID] = true
	}

	foods := make(map[int64]bool, len(catalog.FoodItems))
	for _, food := range catalog.FoodItems {
		if food.ID == 0 {
			t.Fatal("food id must not be zero")
		}
		if !regions[food.RegionID] {
			t.Fatalf("food %d references missing region %d", food.ID, food.RegionID)
		}
		if food.Status == "" {
			t.Fatalf("food %d has empty status", food.ID)
		}
		foods[food.ID] = true
	}

	shops := make(map[int64]bool, len(catalog.Shops))
	for _, shop := range catalog.Shops {
		if shop.ID == 0 {
			t.Fatal("shop id must not be zero")
		}
		if !regions[shop.RegionID] {
			t.Fatalf("shop %d references missing region %d", shop.ID, shop.RegionID)
		}
		if shop.Status == "" {
			t.Fatalf("shop %d has empty status", shop.ID)
		}
		shops[shop.ID] = true
	}

	foodShops := make(map[int64]FoodShop, len(catalog.FoodShops))
	for _, relation := range catalog.FoodShops {
		if !foods[relation.FoodItemID] {
			t.Fatalf("food shop %d references missing food %d", relation.ID, relation.FoodItemID)
		}
		if !shops[relation.ShopID] {
			t.Fatalf("food shop %d references missing shop %d", relation.ID, relation.ShopID)
		}
		if relation.CurrentSupplyStatus == "" {
			t.Fatalf("food shop %d has empty supply status", relation.ID)
		}
		foodShops[relation.ID] = relation
	}

	hunters := make(map[int64]bool, len(catalog.Hunters))
	for _, hunter := range catalog.Hunters {
		if hunter.ID == 0 {
			t.Fatal("hunter id must not be zero")
		}
		if !regions[hunter.HomeRegionID] {
			t.Fatalf("hunter %d references missing region %d", hunter.ID, hunter.HomeRegionID)
		}
		hunters[hunter.ID] = true
	}

	for _, evidence := range catalog.Evidence {
		if !hunters[evidence.HunterID] {
			t.Fatalf("evidence %d references missing hunter %d", evidence.ID, evidence.HunterID)
		}
		if !foods[evidence.FoodItemID] {
			t.Fatalf("evidence %d references missing food %d", evidence.ID, evidence.FoodItemID)
		}
		if !shops[evidence.ShopID] {
			t.Fatalf("evidence %d references missing shop %d", evidence.ID, evidence.ShopID)
		}
		if evidence.Recommendation == "" {
			t.Fatalf("evidence %d has empty recommendation", evidence.ID)
		}
	}

	for _, log := range catalog.SupplyStatusLogs {
		if _, ok := foodShops[log.FoodShopID]; !ok {
			t.Fatalf("status log %d references missing food shop %d", log.ID, log.FoodShopID)
		}
		if log.Status == "" {
			t.Fatalf("status log %d has empty status", log.ID)
		}
	}

	shopsByID := make(map[int64]Shop, len(catalog.Shops))
	for _, shop := range catalog.Shops {
		shopsByID[shop.ID] = shop
	}

	for _, cert := range catalog.ShopCertifications {
		if _, ok := shopsByID[cert.ShopID]; !ok {
			t.Fatalf("shop certification %d references missing shop %d", cert.ID, cert.ShopID)
		}
	}

	for _, update := range catalog.ShopUpdates {
		if _, ok := shopsByID[update.ShopID]; !ok {
			t.Fatalf("shop update %d references missing shop %d", update.ID, update.ShopID)
		}
		if update.Title == "" {
			t.Fatalf("shop update %d has empty title", update.ID)
		}
	}

	for _, lead := range catalog.DiscoveryLeads {
		if !regions[lead.RegionID] {
			t.Fatalf("discovery lead %d references missing region %d", lead.ID, lead.RegionID)
		}
		if lead.FoodItemID > 0 && !foods[lead.FoodItemID] {
			t.Fatalf("discovery lead %d references missing food %d", lead.ID, lead.FoodItemID)
		}
		if lead.ShopID > 0 && !shops[lead.ShopID] {
			t.Fatalf("discovery lead %d references missing shop %d", lead.ID, lead.ShopID)
		}
		if lead.FoodShopID > 0 {
			if _, ok := foodShops[lead.FoodShopID]; !ok {
				t.Fatalf("discovery lead %d references missing food shop %d", lead.ID, lead.FoodShopID)
			}
		}
		if lead.Title == "" {
			t.Fatalf("discovery lead %d has empty title", lead.ID)
		}
	}
}
