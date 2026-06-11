package repository

import (
	"sort"
	"strings"
	"sync"
	"time"

	"dianzhu/backend/internal/localfood"
)

type MemoryRepository struct {
	mu      sync.RWMutex
	catalog localfood.Catalog
}

func NewMemoryRepository(catalog localfood.Catalog) *MemoryRepository {
	return &MemoryRepository{catalog: catalog}
}

func NewDefaultMemoryRepository() *MemoryRepository {
	return NewMemoryRepository(localfood.DefaultCatalog())
}

func (r *MemoryRepository) ListRegions() []localfood.Region {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := append([]localfood.Region(nil), r.catalog.Regions...)
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].ID < items[j].ID
	})
	return items
}

func (r *MemoryRepository) FindRegion(regionID int64) (localfood.Region, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, region := range r.catalog.Regions {
		if region.ID == regionID {
			return region, true
		}
	}
	return localfood.Region{}, false
}

func (r *MemoryRepository) ListFoodsByRegion(regionID int64) []localfood.FoodItem {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]localfood.FoodItem, 0)
	for _, food := range r.catalog.FoodItems {
		if food.RegionID == regionID {
			items = append(items, food)
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].ID < items[j].ID
	})
	return items
}

func (r *MemoryRepository) FindFood(foodID int64) (localfood.FoodItem, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, food := range r.catalog.FoodItems {
		if food.ID == foodID {
			return food, true
		}
	}
	return localfood.FoodItem{}, false
}

func (r *MemoryRepository) ListFoodShopsByFood(foodID int64) []localfood.FoodShop {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]localfood.FoodShop, 0)
	for _, relation := range r.catalog.FoodShops {
		if relation.FoodItemID == foodID {
			items = append(items, relation)
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		return relationRank(items[i]) < relationRank(items[j])
	})
	return items
}

func (r *MemoryRepository) ListFoodShopsByShop(shopID int64) []localfood.FoodShop {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]localfood.FoodShop, 0)
	for _, relation := range r.catalog.FoodShops {
		if relation.ShopID == shopID {
			items = append(items, relation)
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		return relationRank(items[i]) < relationRank(items[j])
	})
	return items
}

func (r *MemoryRepository) FindShop(shopID int64) (localfood.Shop, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, shop := range r.catalog.Shops {
		if shop.ID == shopID {
			return shop, true
		}
	}
	return localfood.Shop{}, false
}

func (r *MemoryRepository) ListEvidenceByFood(foodID int64) []localfood.Evidence {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]localfood.Evidence, 0)
	for _, evidence := range r.catalog.Evidence {
		if evidence.FoodItemID == foodID {
			items = append(items, evidence)
		}
	}
	sortEvidence(items)
	return items
}

func (r *MemoryRepository) ListEvidenceByShop(shopID int64) []localfood.Evidence {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]localfood.Evidence, 0)
	for _, evidence := range r.catalog.Evidence {
		if evidence.ShopID == shopID {
			items = append(items, evidence)
		}
	}
	sortEvidence(items)
	return items
}

func (r *MemoryRepository) ListRecentEvidence(limit int) []localfood.Evidence {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := append([]localfood.Evidence(nil), r.catalog.Evidence...)
	sortEvidence(items)
	if limit > 0 && len(items) > limit {
		return items[:limit]
	}
	return items
}

func (r *MemoryRepository) ListDiscoveryLeads(regionID int64, leadType string, limit int) []localfood.DiscoveryLead {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]localfood.DiscoveryLead, 0, len(r.catalog.DiscoveryLeads))
	for _, lead := range r.catalog.DiscoveryLeads {
		if regionID > 0 && lead.RegionID != regionID {
			continue
		}
		if strings.TrimSpace(leadType) != "" && string(lead.LeadType) != strings.TrimSpace(leadType) {
			continue
		}
		items = append(items, lead)
	}
	sort.SliceStable(items, func(i, j int) bool {
		if !items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].CreatedAt.After(items[j].CreatedAt)
		}
		return items[i].ID > items[j].ID
	})
	if limit > 0 && len(items) > limit {
		return items[:limit]
	}
	return items
}

func (r *MemoryRepository) AddDiscoveryLead(lead localfood.DiscoveryLead) localfood.DiscoveryLead {
	r.mu.Lock()
	defer r.mu.Unlock()

	lead.ID = nextDiscoveryLeadID(r.catalog.DiscoveryLeads)
	if lead.HappenedAt.IsZero() {
		lead.HappenedAt = time.Now().UTC()
	}
	if lead.CreatedAt.IsZero() {
		lead.CreatedAt = time.Now().UTC()
	}
	if lead.VerificationStatus == "" {
		lead.VerificationStatus = localfood.DiscoveryLeadPending
	}
	r.catalog.DiscoveryLeads = append(r.catalog.DiscoveryLeads, lead)
	return lead
}

func (r *MemoryRepository) FindHunter(hunterID int64) (localfood.Hunter, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, hunter := range r.catalog.Hunters {
		if hunter.ID == hunterID {
			return hunter, true
		}
	}
	return localfood.Hunter{}, false
}

func (r *MemoryRepository) Search(query string) []SearchResult {
	r.mu.RLock()
	defer r.mu.RUnlock()

	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return []SearchResult{}
	}

	results := make([]SearchResult, 0)
	for _, food := range r.catalog.FoodItems {
		if contains(food.Name, query) || contains(food.Description, query) || contains(food.LocalReason, query) {
			results = append(results, SearchResult{
				Type:   "food_item",
				ID:     food.ID,
				Label:  food.Name,
				Source: food,
			})
		}
	}
	for _, shop := range r.catalog.Shops {
		if contains(shop.Name, query) || contains(shop.Address, query) || contains(shop.ShopType, query) {
			results = append(results, SearchResult{
				Type:   "shop",
				ID:     shop.ID,
				Label:  shop.Name,
				Source: shop,
			})
		}
	}
	for _, region := range r.catalog.Regions {
		if contains(region.Name, query) || contains(region.FoodCultureSummary, query) {
			results = append(results, SearchResult{
				Type:   "region",
				ID:     region.ID,
				Label:  region.Name,
				Source: region,
			})
		}
	}

	return results
}

func (r *MemoryRepository) FindFoodShop(foodShopID int64) (localfood.FoodShop, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, relation := range r.catalog.FoodShops {
		if relation.ID == foodShopID {
			return relation, true
		}
	}
	return localfood.FoodShop{}, false
}

func (r *MemoryRepository) FindFoodShopByFoodAndShop(foodID int64, shopID int64) (localfood.FoodShop, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, relation := range r.catalog.FoodShops {
		if relation.FoodItemID == foodID && relation.ShopID == shopID {
			return relation, true
		}
	}
	return localfood.FoodShop{}, false
}

func (r *MemoryRepository) AddEvidence(evidence localfood.Evidence) localfood.Evidence {
	r.mu.Lock()
	defer r.mu.Unlock()

	evidence.ID = nextEvidenceID(r.catalog.Evidence)
	if evidence.PostedAt.IsZero() {
		evidence.PostedAt = time.Now().UTC()
	}
	r.catalog.Evidence = append(r.catalog.Evidence, evidence)
	return evidence
}

func (r *MemoryRepository) AddSupplyStatusLog(log localfood.SupplyStatusLog) (localfood.SupplyStatusLog, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for index, relation := range r.catalog.FoodShops {
		if relation.ID != log.FoodShopID {
			continue
		}
		log.ID = nextSupplyStatusLogID(r.catalog.SupplyStatusLogs)
		if log.CreatedAt.IsZero() {
			log.CreatedAt = time.Now().UTC()
		}
		r.catalog.SupplyStatusLogs = append(r.catalog.SupplyStatusLogs, log)
		r.catalog.FoodShops[index].CurrentSupplyStatus = log.Status
		r.catalog.FoodShops[index].LatestStatusSource = log.SourceType
		r.catalog.FoodShops[index].LatestStatusAt = log.CreatedAt
		return log, true
	}
	return localfood.SupplyStatusLog{}, false
}

func (r *MemoryRepository) ListSavedItems(userID int64) []localfood.SavedItem {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]localfood.SavedItem, 0)
	for _, item := range r.catalog.SavedItems {
		if item.UserID == userID {
			items = append(items, item)
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return items
}

func (r *MemoryRepository) IsSavedItem(userID int64, targetType localfood.ProfileTargetType, targetID int64) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.findSavedItemIndexLocked(userID, targetType, targetID) >= 0
}

func (r *MemoryRepository) SaveItem(userID int64, targetType localfood.ProfileTargetType, targetID int64) localfood.SavedItem {
	r.mu.Lock()
	defer r.mu.Unlock()

	if index := r.findSavedItemIndexLocked(userID, targetType, targetID); index >= 0 {
		return r.catalog.SavedItems[index]
	}
	item := localfood.SavedItem{
		ID:         nextSavedItemID(r.catalog.SavedItems),
		UserID:     userID,
		TargetType: targetType,
		TargetID:   targetID,
		CreatedAt:  time.Now().UTC(),
	}
	r.catalog.SavedItems = append(r.catalog.SavedItems, item)
	return item
}

func (r *MemoryRepository) UnsaveItem(userID int64, targetType localfood.ProfileTargetType, targetID int64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	index := r.findSavedItemIndexLocked(userID, targetType, targetID)
	if index < 0 {
		return false
	}
	r.catalog.SavedItems = append(r.catalog.SavedItems[:index], r.catalog.SavedItems[index+1:]...)
	return true
}

func (r *MemoryRepository) ListSubscriptions(userID int64) []localfood.Subscription {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]localfood.Subscription, 0)
	for _, item := range r.catalog.Subscriptions {
		if item.UserID == userID {
			items = append(items, item)
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return items
}

func (r *MemoryRepository) CreateSubscription(subscription localfood.Subscription) localfood.Subscription {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, item := range r.catalog.Subscriptions {
		if item.UserID == subscription.UserID &&
			item.SubscriptionType == subscription.SubscriptionType &&
			item.TargetType == subscription.TargetType &&
			item.TargetID == subscription.TargetID {
			return item
		}
	}
	subscription.ID = nextSubscriptionID(r.catalog.Subscriptions)
	if subscription.CreatedAt.IsZero() {
		subscription.CreatedAt = time.Now().UTC()
	}
	if subscription.Status == "" {
		subscription.Status = "active"
	}
	r.catalog.Subscriptions = append(r.catalog.Subscriptions, subscription)
	return subscription
}

func (r *MemoryRepository) DeleteSubscription(userID int64, subscriptionID int64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	for index, item := range r.catalog.Subscriptions {
		if item.UserID == userID && item.ID == subscriptionID {
			r.catalog.Subscriptions = append(r.catalog.Subscriptions[:index], r.catalog.Subscriptions[index+1:]...)
			return true
		}
	}
	return false
}

func (r *MemoryRepository) findSavedItemIndexLocked(userID int64, targetType localfood.ProfileTargetType, targetID int64) int {
	for index, item := range r.catalog.SavedItems {
		if item.UserID == userID && item.TargetType == targetType && item.TargetID == targetID {
			return index
		}
	}
	return -1
}

type SearchResult struct {
	Type   string
	ID     int64
	Label  string
	Source any
}

func sortEvidence(items []localfood.Evidence) {
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].PostedAt.After(items[j].PostedAt)
	})
}

func relationRank(item localfood.FoodShop) int {
	switch item.SignatureLevel {
	case localfood.SignatureLevelMustTry:
		return 0
	case localfood.SignatureLevelRecommended:
		return 1
	case localfood.SignatureLevelOptional:
		return 2
	default:
		return 3
	}
}

func contains(value string, query string) bool {
	return strings.Contains(strings.ToLower(value), query)
}

func nextEvidenceID(items []localfood.Evidence) int64 {
	var maxID int64 = 5000
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextSupplyStatusLogID(items []localfood.SupplyStatusLog) int64 {
	var maxID int64 = 6000
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextSavedItemID(items []localfood.SavedItem) int64 {
	var maxID int64 = 7000
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func (r *MemoryRepository) ListShopCertificationsByShop(shopID int64) []localfood.ShopCertification {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]localfood.ShopCertification, 0)
	for _, c := range r.catalog.ShopCertifications {
		if c.ShopID == shopID {
			items = append(items, c)
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return items
}

func (r *MemoryRepository) AddShopCertification(cert localfood.ShopCertification) localfood.ShopCertification {
	r.mu.Lock()
	defer r.mu.Unlock()

	cert.ID = nextShopCertificationID(r.catalog.ShopCertifications)
	if cert.CreatedAt.IsZero() {
		cert.CreatedAt = time.Now().UTC()
	}
	if cert.UpdatedAt.IsZero() {
		cert.UpdatedAt = cert.CreatedAt
	}
	r.catalog.ShopCertifications = append(r.catalog.ShopCertifications, cert)

	for i, shop := range r.catalog.Shops {
		if shop.ID == cert.ShopID {
			r.catalog.Shops[i].CertificationStatus = cert.Status
			r.catalog.Shops[i].CertifiedUntil = &cert.ExpiresAt
			r.catalog.Shops[i].CanPublishOfficialUpdates = (cert.Status == localfood.CertificationStatusCertified)
			break
		}
	}
	return cert
}

func (r *MemoryRepository) ListShopUpdatesByShop(shopID int64) []localfood.ShopUpdate {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]localfood.ShopUpdate, 0)
	for _, u := range r.catalog.ShopUpdates {
		if u.ShopID == shopID {
			items = append(items, u)
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return items
}

func (r *MemoryRepository) AddShopUpdate(update localfood.ShopUpdate) localfood.ShopUpdate {
	r.mu.Lock()
	defer r.mu.Unlock()

	update.ID = nextShopUpdateID(r.catalog.ShopUpdates)
	if update.CreatedAt.IsZero() {
		update.CreatedAt = time.Now().UTC()
	}
	if update.UpdatedAt.IsZero() {
		update.UpdatedAt = update.CreatedAt
	}
	r.catalog.ShopUpdates = append(r.catalog.ShopUpdates, update)
	return update
}

func nextShopCertificationID(items []localfood.ShopCertification) int64 {
	var maxID int64 = 10000
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextShopUpdateID(items []localfood.ShopUpdate) int64 {
	var maxID int64 = 11000
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextDiscoveryLeadID(items []localfood.DiscoveryLead) int64 {
	var maxID int64 = 12000
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func nextSubscriptionID(items []localfood.Subscription) int64 {
	var maxID int64 = 9000
	for _, item := range items {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}
