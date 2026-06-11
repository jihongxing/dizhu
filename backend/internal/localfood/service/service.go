package service

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"dianzhu/backend/internal/localfood"
	"dianzhu/backend/internal/localfood/dto"
	"dianzhu/backend/internal/localfood/repository"
)

type Repository interface {
	ListRegions() []localfood.Region
	FindRegion(regionID int64) (localfood.Region, bool)
	ListFoodsByRegion(regionID int64) []localfood.FoodItem
	FindFood(foodID int64) (localfood.FoodItem, bool)
	ListFoodShopsByFood(foodID int64) []localfood.FoodShop
	ListFoodShopsByShop(shopID int64) []localfood.FoodShop
	FindShop(shopID int64) (localfood.Shop, bool)
	ListEvidenceByFood(foodID int64) []localfood.Evidence
	ListEvidenceByShop(shopID int64) []localfood.Evidence
	ListRecentEvidence(limit int) []localfood.Evidence
	ListDiscoveryLeads(regionID int64, leadType string, limit int) []localfood.DiscoveryLead
	AddDiscoveryLead(lead localfood.DiscoveryLead) localfood.DiscoveryLead
	FindHunter(hunterID int64) (localfood.Hunter, bool)
	Search(query string) []repository.SearchResult
	FindFoodShop(foodShopID int64) (localfood.FoodShop, bool)
	FindFoodShopByFoodAndShop(foodID int64, shopID int64) (localfood.FoodShop, bool)
	AddEvidence(evidence localfood.Evidence) localfood.Evidence
	AddSupplyStatusLog(log localfood.SupplyStatusLog) (localfood.SupplyStatusLog, bool)
	ListSavedItems(userID int64) []localfood.SavedItem
	IsSavedItem(userID int64, targetType localfood.ProfileTargetType, targetID int64) bool
	SaveItem(userID int64, targetType localfood.ProfileTargetType, targetID int64) localfood.SavedItem
	UnsaveItem(userID int64, targetType localfood.ProfileTargetType, targetID int64) bool
	ListSubscriptions(userID int64) []localfood.Subscription
	CreateSubscription(subscription localfood.Subscription) localfood.Subscription
	DeleteSubscription(userID int64, subscriptionID int64) bool
	ListShopCertificationsByShop(shopID int64) []localfood.ShopCertification
	AddShopCertification(cert localfood.ShopCertification) localfood.ShopCertification
	ListShopUpdatesByShop(shopID int64) []localfood.ShopUpdate
	AddShopUpdate(update localfood.ShopUpdate) localfood.ShopUpdate
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) ListRegions() dto.RegionListResponse {
	regions := s.repository.ListRegions()
	items := make([]dto.RegionItem, 0, len(regions))
	for _, region := range regions {
		items = append(items, toRegionItem(region))
	}
	return dto.RegionListResponse{Items: items}
}

func (s *Service) GetRegion(regionID int64) (dto.RegionItem, bool) {
	region, ok := s.repository.FindRegion(regionID)
	if !ok {
		return dto.RegionItem{}, false
	}
	return toRegionItem(region), true
}

func (s *Service) ListFoodsByRegion(regionID int64) (dto.FoodListResponse, bool) {
	if _, ok := s.repository.FindRegion(regionID); !ok {
		return dto.FoodListResponse{}, false
	}
	foods := s.repository.ListFoodsByRegion(regionID)
	items := make([]dto.FoodItem, 0, len(foods))
	for _, food := range foods {
		items = append(items, toFoodItem(food))
	}
	return dto.FoodListResponse{Items: items}, true
}

func (s *Service) GetFoodDetail(foodID int64) (dto.FoodDetailResponse, bool) {
	food, ok := s.repository.FindFood(foodID)
	if !ok {
		return dto.FoodDetailResponse{}, false
	}
	region, _ := s.repository.FindRegion(food.RegionID)
	relations := s.repository.ListFoodShopsByFood(food.ID)
	candidates := make([]dto.ShopCandidateItem, 0, len(relations))
	for _, relation := range relations {
		shop, ok := s.repository.FindShop(relation.ShopID)
		if !ok {
			continue
		}
		candidates = append(candidates, s.toShopCandidateItem(relation, shop))
	}
	evidence := s.toEvidenceItems(s.repository.ListEvidenceByFood(food.ID))

	return dto.FoodDetailResponse{
		FoodItem:       toFoodItem(food),
		Region:         toRegionItem(region),
		SupplySummary:  toSupplySummary(relations),
		ShopCandidates: candidates,
		RecentEvidence: evidence,
	}, true
}

func (s *Service) ListShopsByFood(foodID int64) (dto.ShopListResponse, bool) {
	if _, ok := s.repository.FindFood(foodID); !ok {
		return dto.ShopListResponse{}, false
	}
	relations := s.repository.ListFoodShopsByFood(foodID)
	items := make([]dto.ShopCandidateItem, 0, len(relations))
	for _, relation := range relations {
		shop, ok := s.repository.FindShop(relation.ShopID)
		if !ok {
			continue
		}
		items = append(items, s.toShopCandidateItem(relation, shop))
	}
	return dto.ShopListResponse{Items: items}, true
}

func (s *Service) GetShopDetail(shopID int64) (dto.ShopDetailResponse, bool) {
	shop, ok := s.repository.FindShop(shopID)
	if !ok {
		return dto.ShopDetailResponse{}, false
	}
	region, _ := s.repository.FindRegion(shop.RegionID)
	relations := s.repository.ListFoodShopsByShop(shop.ID)
	featuredFoods := make([]dto.FoodShopItem, 0, len(relations))
	for _, relation := range relations {
		food, ok := s.repository.FindFood(relation.FoodItemID)
		if !ok {
			continue
		}
		featuredFoods = append(featuredFoods, toFoodShopItem(relation, food))
	}

	return dto.ShopDetailResponse{
		ShopItem:       toShopItem(shop),
		Region:         toRegionItem(region),
		FeaturedFoods:  featuredFoods,
		RecentEvidence: s.toEvidenceItems(s.repository.ListEvidenceByShop(shop.ID)),
	}, true
}

func (s *Service) ListEvidenceByShop(shopID int64) (dto.EvidenceListResponse, bool) {
	if _, ok := s.repository.FindShop(shopID); !ok {
		return dto.EvidenceListResponse{}, false
	}
	return dto.EvidenceListResponse{Items: s.toEvidenceItems(s.repository.ListEvidenceByShop(shopID))}, true
}

func (s *Service) ListRecentEvidence(limit int) dto.EvidenceListResponse {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return dto.EvidenceListResponse{Items: s.toEvidenceItems(s.repository.ListRecentEvidence(limit))}
}

func (s *Service) ListDiscoveryLeads(regionID int64, leadType string, limit int) dto.DiscoveryLeadListResponse {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	items := s.repository.ListDiscoveryLeads(regionID, strings.TrimSpace(leadType), limit)
	result := make([]dto.DiscoveryLeadItem, 0, len(items))
	for _, item := range items {
		result = append(result, s.toDiscoveryLeadItem(item))
	}
	return dto.DiscoveryLeadListResponse{Items: result}
}

func (s *Service) Search(query string) dto.SearchResponse {
	query = strings.TrimSpace(query)
	results := s.repository.Search(query)
	items := make([]dto.SearchResultItem, 0, len(results))
	for _, result := range results {
		switch source := result.Source.(type) {
		case localfood.FoodItem:
			region, _ := s.repository.FindRegion(source.RegionID)
			items = append(items, dto.SearchResultItem{
				Type:          result.Type,
				ID:            source.ID,
				Label:         source.Name,
				Subtitle:      source.LocalReason,
				RegionID:      source.RegionID,
				RegionName:    region.Name,
				Status:        string(source.Status),
				HighlightTags: foodHighlightTags(source),
			})
		case localfood.Shop:
			region, _ := s.repository.FindRegion(source.RegionID)
			items = append(items, dto.SearchResultItem{
				Type:          result.Type,
				ID:            source.ID,
				Label:         source.Name,
				Subtitle:      source.Address,
				RegionID:      source.RegionID,
				RegionName:    region.Name,
				Status:        string(source.Status),
				HighlightTags: []string{source.PriceRange, source.TouristRiskLevel},
			})
		case localfood.Region:
			items = append(items, dto.SearchResultItem{
				Type:          result.Type,
				ID:            source.ID,
				Label:         source.Name,
				Subtitle:      source.FoodCultureSummary,
				RegionID:      source.ID,
				RegionName:    source.Name,
				HighlightTags: []string{string(source.RegionType)},
			})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Type == items[j].Type {
			return items[i].ID < items[j].ID
		}
		return typeRank(items[i].Type) < typeRank(items[j].Type)
	})
	return dto.SearchResponse{
		Query: query,
		Total: len(items),
		Items: items,
	}
}

func (s *Service) CreateEvidence(request dto.CreateEvidenceRequest) (dto.EvidenceItem, error) {
	hunter, ok := s.repository.FindHunter(request.HunterID)
	if !ok {
		return dto.EvidenceItem{}, fmt.Errorf("hunter not found")
	}
	food, ok := s.repository.FindFood(request.FoodItemID)
	if !ok {
		return dto.EvidenceItem{}, fmt.Errorf("food item not found")
	}
	shop, ok := s.repository.FindShop(request.ShopID)
	if !ok {
		return dto.EvidenceItem{}, fmt.Errorf("shop not found")
	}
	relation, ok := s.repository.FindFoodShopByFoodAndShop(food.ID, shop.ID)
	if !ok {
		return dto.EvidenceItem{}, fmt.Errorf("food shop relation not found")
	}

	visitedAt, err := parseRequiredTime(request.VisitedAt)
	if err != nil {
		return dto.EvidenceItem{}, fmt.Errorf("visited_at must be RFC3339")
	}
	recommendation, err := parseRecommendation(request.Recommendation)
	if err != nil {
		return dto.EvidenceItem{}, err
	}
	status, err := parseSupplyStatus(request.StatusObserved)
	if err != nil {
		return dto.EvidenceItem{}, err
	}
	if strings.TrimSpace(request.Reason) == "" {
		return dto.EvidenceItem{}, fmt.Errorf("reason is required")
	}
	if len(request.OrderedItems) == 0 {
		return dto.EvidenceItem{}, fmt.Errorf("ordered_items is required")
	}

	now := time.Now().UTC()
	evidence := s.repository.AddEvidence(localfood.Evidence{
		HunterID:        hunter.ID,
		FoodItemID:      food.ID,
		ShopID:          shop.ID,
		VisitedAt:       visitedAt,
		PostedAt:        now,
		Photos:          compactStrings(request.Photos),
		OrderedItems:    compactStrings(request.OrderedItems),
		PricePaid:       strings.TrimSpace(request.PricePaid),
		Recommendation:  recommendation,
		Reason:          strings.TrimSpace(request.Reason),
		LocalityComment: strings.TrimSpace(request.LocalityComment),
		TouristComment:  strings.TrimSpace(request.TouristComment),
		StatusObserved:  status,
		IsRepeatVisit:   request.IsRepeatVisit,
	})
	s.repository.AddSupplyStatusLog(localfood.SupplyStatusLog{
		FoodShopID: relation.ID,
		Status:     status,
		SourceType: localfood.StatusSourceHunter,
		SourceID:   hunter.ID,
		Note:       evidence.Reason,
		CreatedAt:  now,
	})
	s.repository.AddDiscoveryLead(localfood.DiscoveryLead{
		RegionID:           food.RegionID,
		LeadType:           evidenceLeadType(evidence),
		FoodItemID:         food.ID,
		ShopID:             shop.ID,
		FoodShopID:         relation.ID,
		SourceType:         localfood.DiscoveryLeadSourceHunter,
		SourceID:           hunter.ID,
		Title:              discoveryEvidenceTitle(food, shop, evidence),
		Body:               evidence.Reason,
		VerificationStatus: localfood.DiscoveryLeadConfirmed,
		HappenedAt:         evidence.VisitedAt,
		CreatedAt:          evidence.PostedAt,
	})

	return s.evidenceToItem(evidence), nil
}

func (s *Service) CreateSupplyStatusLog(foodShopID int64, request dto.CreateSupplyStatusLogRequest) (dto.SupplyStatusLogItem, error) {
	relation, ok := s.repository.FindFoodShop(foodShopID)
	if !ok {
		return dto.SupplyStatusLogItem{}, fmt.Errorf("food shop relation not found")
	}
	status, err := parseSupplyStatus(request.Status)
	if err != nil {
		return dto.SupplyStatusLogItem{}, err
	}
	sourceType, err := parseStatusSource(request.SourceType)
	if err != nil {
		return dto.SupplyStatusLogItem{}, err
	}
	if request.SourceID <= 0 {
		return dto.SupplyStatusLogItem{}, fmt.Errorf("source_id is required")
	}
	if strings.TrimSpace(request.Note) == "" {
		return dto.SupplyStatusLogItem{}, fmt.Errorf("note is required")
	}
	var validUntil *time.Time
	if strings.TrimSpace(request.ValidUntil) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(request.ValidUntil))
		if err != nil {
			return dto.SupplyStatusLogItem{}, fmt.Errorf("valid_until must be RFC3339")
		}
		validUntil = &parsed
	}

	created, ok := s.repository.AddSupplyStatusLog(localfood.SupplyStatusLog{
		FoodShopID: relation.ID,
		Status:     status,
		SourceType: sourceType,
		SourceID:   request.SourceID,
		Note:       strings.TrimSpace(request.Note),
		CreatedAt:  time.Now().UTC(),
		ValidUntil: validUntil,
	})
	if !ok {
		return dto.SupplyStatusLogItem{}, fmt.Errorf("food shop relation not found")
	}
	return toSupplyStatusLogItem(created), nil
}

func (s *Service) ListSavedItems(userID int64) dto.SavedItemListResponse {
	items := s.repository.ListSavedItems(userID)
	result := make([]dto.SavedItem, 0, len(items))
	for _, item := range items {
		if mapped, ok := s.toSavedItem(item); ok {
			result = append(result, mapped)
		}
	}
	return dto.SavedItemListResponse{Items: result}
}

func (s *Service) IsSavedItem(userID int64, targetType string, targetID int64) (dto.SavedItemState, error) {
	parsedType, err := parseProfileTargetType(targetType)
	if err != nil {
		return dto.SavedItemState{}, err
	}
	if !s.targetExists(parsedType, targetID) {
		return dto.SavedItemState{}, fmt.Errorf("target not found")
	}
	return dto.SavedItemState{
		TargetType: string(parsedType),
		TargetID:   targetID,
		Saved:      s.repository.IsSavedItem(userID, parsedType, targetID),
	}, nil
}

func (s *Service) SaveItem(userID int64, request dto.SaveItemRequest) (dto.SavedItemState, error) {
	targetType, err := parseProfileTargetType(request.TargetType)
	if err != nil {
		return dto.SavedItemState{}, err
	}
	if !s.targetExists(targetType, request.TargetID) {
		return dto.SavedItemState{}, fmt.Errorf("target not found")
	}
	s.repository.SaveItem(userID, targetType, request.TargetID)
	return dto.SavedItemState{
		TargetType: string(targetType),
		TargetID:   request.TargetID,
		Saved:      true,
	}, nil
}

func (s *Service) UnsaveItem(userID int64, targetType string, targetID int64) (dto.SavedItemState, error) {
	parsedType, err := parseProfileTargetType(targetType)
	if err != nil {
		return dto.SavedItemState{}, err
	}
	if !s.targetExists(parsedType, targetID) {
		return dto.SavedItemState{}, fmt.Errorf("target not found")
	}
	s.repository.UnsaveItem(userID, parsedType, targetID)
	return dto.SavedItemState{
		TargetType: string(parsedType),
		TargetID:   targetID,
		Saved:      false,
	}, nil
}

func (s *Service) ListSubscriptions(userID int64) dto.SubscriptionListResponse {
	items := s.repository.ListSubscriptions(userID)
	result := make([]dto.SubscriptionItem, 0, len(items))
	for _, item := range items {
		if mapped, ok := s.toSubscriptionItem(item); ok {
			result = append(result, mapped)
		}
	}
	return dto.SubscriptionListResponse{Items: result}
}

func (s *Service) CreateSubscription(userID int64, request dto.CreateSubscriptionRequest) (dto.SubscriptionItem, error) {
	targetType, err := parseProfileTargetType(request.TargetType)
	if err != nil {
		return dto.SubscriptionItem{}, err
	}
	subscriptionType, err := parseSubscriptionType(request.SubscriptionType)
	if err != nil {
		return dto.SubscriptionItem{}, err
	}
	if !s.subscriptionMatchesTarget(subscriptionType, targetType) {
		return dto.SubscriptionItem{}, fmt.Errorf("subscription target mismatch")
	}
	if !s.targetExists(targetType, request.TargetID) {
		return dto.SubscriptionItem{}, fmt.Errorf("target not found")
	}
	channel := strings.TrimSpace(request.NotifyChannel)
	if channel == "" {
		channel = "in_app"
	}
	created := s.repository.CreateSubscription(localfood.Subscription{
		UserID:           userID,
		SubscriptionType: subscriptionType,
		TargetType:       targetType,
		TargetID:         request.TargetID,
		NotifyChannel:    channel,
		Status:           "active",
		CreatedAt:        time.Now().UTC(),
	})
	item, _ := s.toSubscriptionItem(created)
	return item, nil
}

func (s *Service) DeleteSubscription(userID int64, subscriptionID int64) bool {
	return s.repository.DeleteSubscription(userID, subscriptionID)
}

func (s *Service) GetShopCertification(shopID int64) (dto.ShopCertificationItem, bool) {
	if _, ok := s.repository.FindShop(shopID); !ok {
		return dto.ShopCertificationItem{}, false
	}
	certs := s.repository.ListShopCertificationsByShop(shopID)
	if len(certs) == 0 {
		return dto.ShopCertificationItem{}, false
	}
	return toShopCertificationItem(certs[0]), true
}

func (s *Service) CreateShopCertification(shopID int64, request dto.CreateShopCertificationRequest) (dto.ShopCertificationItem, error) {
	shop, ok := s.repository.FindShop(shopID)
	if !ok {
		return dto.ShopCertificationItem{}, fmt.Errorf("shop not found")
	}
	if shop.CertificationStatus == localfood.CertificationStatusCertified {
		return dto.ShopCertificationItem{}, fmt.Errorf("shop already certified")
	}

	now := time.Now().UTC()
	expiresAt := now.AddDate(1, 0, 0)
	cert := s.repository.AddShopCertification(localfood.ShopCertification{
		ShopID:    shop.ID,
		Status:    localfood.CertificationStatusCertified,
		FeePaid:   360.00,
		PaymentID: strings.TrimSpace(request.PaymentID),
		StartedAt: now,
		ExpiresAt: expiresAt,
		CreatedAt: now,
		UpdatedAt: now,
	})
	return toShopCertificationItem(cert), nil
}

func (s *Service) ListShopUpdates(shopID int64) (dto.ShopUpdateListResponse, bool) {
	if _, ok := s.repository.FindShop(shopID); !ok {
		return dto.ShopUpdateListResponse{}, false
	}
	updates := s.repository.ListShopUpdatesByShop(shopID)
	items := make([]dto.ShopUpdateItem, 0, len(updates))
	for _, u := range updates {
		items = append(items, toShopUpdateItem(u))
	}
	return dto.ShopUpdateListResponse{Items: items}, true
}

func (s *Service) CreateShopUpdate(shopID int64, request dto.CreateShopUpdateRequest) (dto.ShopUpdateItem, error) {
	shop, ok := s.repository.FindShop(shopID)
	if !ok {
		return dto.ShopUpdateItem{}, fmt.Errorf("shop not found")
	}
	if !shop.CanPublishOfficialUpdates {
		return dto.ShopUpdateItem{}, fmt.Errorf("shop is not certified to publish official updates")
	}
	title := strings.TrimSpace(request.Title)
	if title == "" {
		return dto.ShopUpdateItem{}, fmt.Errorf("title is required")
	}
	content := strings.TrimSpace(request.Content)
	if content == "" {
		return dto.ShopUpdateItem{}, fmt.Errorf("content is required")
	}

	now := time.Now().UTC()
	update := s.repository.AddShopUpdate(localfood.ShopUpdate{
		ShopID:    shop.ID,
		Title:     title,
		Content:   content,
		CreatedAt: now,
		UpdatedAt: now,
	})
	s.repository.AddDiscoveryLead(localfood.DiscoveryLead{
		RegionID:           shop.RegionID,
		LeadType:           localfood.DiscoveryLeadOfficialUpdatePendingVerification,
		ShopID:             shop.ID,
		SourceType:         localfood.DiscoveryLeadSourceShopOwner,
		SourceID:           shop.ID,
		Title:              title,
		Body:               content,
		VerificationStatus: localfood.DiscoveryLeadPending,
		HappenedAt:         update.CreatedAt,
		CreatedAt:          update.CreatedAt,
	})
	return toShopUpdateItem(update), nil
}

func evidenceLeadType(evidence localfood.Evidence) localfood.DiscoveryLeadType {
	if evidence.IsRepeatVisit {
		return localfood.DiscoveryLeadRepeatVisit
	}
	return localfood.DiscoveryLeadStatusChange
}

func discoveryEvidenceTitle(food localfood.FoodItem, shop localfood.Shop, evidence localfood.Evidence) string {
	if evidence.IsRepeatVisit {
		return fmt.Sprintf("%s复访：%s", shop.Name, food.Name)
	}
	return fmt.Sprintf("%s状态更新：%s", food.Name, shop.Name)
}

func (s *Service) toShopCandidateItem(relation localfood.FoodShop, shop localfood.Shop) dto.ShopCandidateItem {
	evidenceCount := relation.EvidenceCount
	repeatVisitCount := relation.RepeatVisitCount
	if evidenceCount == 0 {
		evidence := s.foodShopEvidence(relation.FoodItemID, relation.ShopID)
		evidenceCount = len(evidence)
		repeatVisitCount = countRepeatVisits(evidence)
	}
	return dto.ShopCandidateItem{
		FoodShopID:            relation.ID,
		Shop:                  toShopItem(shop),
		SignatureLevel:        string(relation.SignatureLevel),
		SupplyType:            string(relation.SupplyType),
		CurrentSupplyStatus:   string(relation.CurrentSupplyStatus),
		LatestStatusSource:    string(relation.LatestStatusSource),
		LatestStatusAt:        formatTime(relation.LatestStatusAt),
		DishEvaluationSummary: relation.DishEvaluationSummary,
		LocalityFit:           relation.LocalityFit,
		AuthenticityNote:      relation.AuthenticityNote,
		RepeatVisitCount:      repeatVisitCount,
		EvidenceCount:         evidenceCount,
		DisputeSummary:        relation.DisputeSummary,
		RiskTags:              relation.RiskTags,
	}
}

func (s *Service) foodShopEvidence(foodID int64, shopID int64) []localfood.Evidence {
	evidence := s.repository.ListEvidenceByFood(foodID)
	filtered := make([]localfood.Evidence, 0, len(evidence))
	for _, item := range evidence {
		if item.ShopID == shopID {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func countRepeatVisits(evidence []localfood.Evidence) int {
	count := 0
	for _, item := range evidence {
		if item.IsRepeatVisit {
			count++
		}
	}
	return count
}

func (s *Service) toDiscoveryLeadItem(item localfood.DiscoveryLead) dto.DiscoveryLeadItem {
	region, _ := s.repository.FindRegion(item.RegionID)
	result := dto.DiscoveryLeadItem{
		ID:                 item.ID,
		LeadType:           string(item.LeadType),
		Region:             toRegionItem(region),
		FoodShopID:         item.FoodShopID,
		SourceType:         string(item.SourceType),
		SourceLabel:        s.discoverySourceLabel(item.SourceType, item.SourceID),
		Title:              item.Title,
		Body:               item.Body,
		VerificationStatus: string(item.VerificationStatus),
		HappenedAt:         formatTime(item.HappenedAt),
		CreatedAt:          formatTime(item.CreatedAt),
	}
	if item.FoodItemID > 0 {
		if food, ok := s.repository.FindFood(item.FoodItemID); ok {
			foodItem := toFoodItem(food)
			result.Food = &foodItem
		}
	}
	if item.ShopID > 0 {
		if shop, ok := s.repository.FindShop(item.ShopID); ok {
			shopItem := toShopItem(shop)
			result.Shop = &shopItem
		}
	}
	if item.FoodShopID > 0 {
		if relation, ok := s.repository.FindFoodShop(item.FoodShopID); ok {
			result.Status = string(relation.CurrentSupplyStatus)
		}
	}
	if evidence, ok := s.matchDiscoveryEvidence(item); ok {
		evidenceItem := s.evidenceToItem(evidence)
		result.Evidence = &evidenceItem
		result.Recommendation = evidenceItem.Recommendation
		if result.Status == "" {
			result.Status = evidenceItem.StatusObserved
		}
	}
	return result
}

func (s *Service) discoverySourceLabel(sourceType localfood.DiscoveryLeadSourceType, sourceID int64) string {
	switch sourceType {
	case localfood.DiscoveryLeadSourceHunter:
		if hunter, ok := s.repository.FindHunter(sourceID); ok {
			return hunter.Name
		}
	case localfood.DiscoveryLeadSourceShopOwner:
		if shop, ok := s.repository.FindShop(sourceID); ok {
			return shop.Name + "官方"
		}
	case localfood.DiscoveryLeadSourcePlatformEditor:
		return "平台整理"
	}
	return "真实用户"
}

func (s *Service) matchDiscoveryEvidence(item localfood.DiscoveryLead) (localfood.Evidence, bool) {
	if item.FoodItemID <= 0 || item.ShopID <= 0 {
		return localfood.Evidence{}, false
	}
	for _, evidence := range s.repository.ListEvidenceByFood(item.FoodItemID) {
		if evidence.ShopID == item.ShopID && evidence.HunterID == item.SourceID {
			return evidence, true
		}
	}
	return localfood.Evidence{}, false
}

func (s *Service) toEvidenceItems(items []localfood.Evidence) []dto.EvidenceItem {
	result := make([]dto.EvidenceItem, 0, len(items))
	for _, item := range items {
		result = append(result, s.evidenceToItem(item))
	}
	return result
}

func (s *Service) evidenceToItem(item localfood.Evidence) dto.EvidenceItem {
	hunter, _ := s.repository.FindHunter(item.HunterID)
	food, _ := s.repository.FindFood(item.FoodItemID)
	shop, _ := s.repository.FindShop(item.ShopID)
	return dto.EvidenceItem{
		ID:              item.ID,
		Hunter:          toHunterItem(hunter),
		FoodItemID:      item.FoodItemID,
		FoodName:        food.Name,
		ShopID:          item.ShopID,
		ShopName:        shop.Name,
		VisitedAt:       formatTime(item.VisitedAt),
		PostedAt:        formatTime(item.PostedAt),
		Photos:          item.Photos,
		OrderedItems:    item.OrderedItems,
		PricePaid:       item.PricePaid,
		Recommendation:  string(item.Recommendation),
		Reason:          item.Reason,
		LocalityComment: item.LocalityComment,
		TouristComment:  item.TouristComment,
		StatusObserved:  string(item.StatusObserved),
		IsRepeatVisit:   item.IsRepeatVisit,
	}
}

func (s *Service) toSavedItem(item localfood.SavedItem) (dto.SavedItem, bool) {
	label, subtitle, status, ok := s.targetDisplay(item.TargetType, item.TargetID)
	if !ok {
		return dto.SavedItem{}, false
	}
	return dto.SavedItem{
		ID:         item.ID,
		TargetType: string(item.TargetType),
		TargetID:   item.TargetID,
		Label:      label,
		Subtitle:   subtitle,
		Status:     status,
		CreatedAt:  formatTime(item.CreatedAt),
	}, true
}

func (s *Service) toSubscriptionItem(item localfood.Subscription) (dto.SubscriptionItem, bool) {
	label, subtitle, _, ok := s.targetDisplay(item.TargetType, item.TargetID)
	if !ok {
		return dto.SubscriptionItem{}, false
	}
	return dto.SubscriptionItem{
		ID:               item.ID,
		SubscriptionType: string(item.SubscriptionType),
		TargetType:       string(item.TargetType),
		TargetID:         item.TargetID,
		Label:            label,
		Subtitle:         subtitle,
		NotifyChannel:    item.NotifyChannel,
		Status:           item.Status,
		CreatedAt:        formatTime(item.CreatedAt),
	}, true
}

func (s *Service) targetDisplay(targetType localfood.ProfileTargetType, targetID int64) (string, string, string, bool) {
	switch targetType {
	case localfood.ProfileTargetFoodItem:
		food, ok := s.repository.FindFood(targetID)
		if !ok {
			return "", "", "", false
		}
		region, _ := s.repository.FindRegion(food.RegionID)
		return food.Name, region.Name + " · " + food.LocalReason, string(food.Status), true
	case localfood.ProfileTargetShop:
		shop, ok := s.repository.FindShop(targetID)
		if !ok {
			return "", "", "", false
		}
		region, _ := s.repository.FindRegion(shop.RegionID)
		return shop.Name, region.Name + " · " + shop.Address, string(shop.Status), true
	case localfood.ProfileTargetRegion:
		region, ok := s.repository.FindRegion(targetID)
		if !ok {
			return "", "", "", false
		}
		return region.Name, region.FoodCultureSummary, string(region.RegionType), true
	default:
		return "", "", "", false
	}
}

func (s *Service) targetExists(targetType localfood.ProfileTargetType, targetID int64) bool {
	_, _, _, ok := s.targetDisplay(targetType, targetID)
	return ok
}

func (s *Service) subscriptionMatchesTarget(subscriptionType localfood.SubscriptionType, targetType localfood.ProfileTargetType) bool {
	switch subscriptionType {
	case localfood.SubscriptionFoodSupplyStatus:
		return targetType == localfood.ProfileTargetFoodItem
	case localfood.SubscriptionShopUpdates:
		return targetType == localfood.ProfileTargetShop
	case localfood.SubscriptionRegionSeasonal:
		return targetType == localfood.ProfileTargetRegion
	default:
		return false
	}
}

func toRegionItem(region localfood.Region) dto.RegionItem {
	return dto.RegionItem{
		ID:                 region.ID,
		Name:               region.Name,
		RegionType:         string(region.RegionType),
		Description:        region.Description,
		FoodCultureSummary: region.FoodCultureSummary,
		CenterLat:          region.CenterLat,
		CenterLng:          region.CenterLng,
	}
}

func toFoodItem(food localfood.FoodItem) dto.FoodItem {
	return dto.FoodItem{
		ID:                      food.ID,
		Name:                    food.Name,
		RegionID:                food.RegionID,
		Category:                string(food.Category),
		SeasonStartMonth:        food.SeasonStartMonth,
		SeasonEndMonth:          food.SeasonEndMonth,
		BestMonths:              food.BestMonths,
		Description:             food.Description,
		LocalReason:             food.LocalReason,
		CommonMisunderstandings: food.CommonMisunderstandings,
		Status:                  string(food.Status),
		VerifiedAt:              formatOptionalTime(food.VerifiedAt),
	}
}

func toShopItem(shop localfood.Shop) dto.ShopItem {
	return dto.ShopItem{
		ID:                        shop.ID,
		LegacyPlaceID:             shop.LegacyPlaceID,
		Name:                      shop.Name,
		RegionID:                  shop.RegionID,
		Address:                   shop.Address,
		GeoLat:                    shop.GeoLat,
		GeoLng:                    shop.GeoLng,
		BusinessHours:             shop.BusinessHours,
		PriceRange:                shop.PriceRange,
		ShopType:                  shop.ShopType,
		Status:                    string(shop.Status),
		TouristRiskLevel:          shop.TouristRiskLevel,
		StabilityScore:            shop.StabilityScore,
		LastVerifiedAt:            formatOptionalTime(shop.LastVerifiedAt),
		CertificationStatus:       string(shop.CertificationStatus),
		CertifiedUntil:            formatOptionalTime(shop.CertifiedUntil),
		CanPublishOfficialUpdates: shop.CanPublishOfficialUpdates,
	}
}

func toFoodShopItem(relation localfood.FoodShop, food localfood.FoodItem) dto.FoodShopItem {
	return dto.FoodShopItem{
		FoodShopID:            relation.ID,
		Food:                  toFoodItem(food),
		SignatureLevel:        string(relation.SignatureLevel),
		SupplyType:            string(relation.SupplyType),
		CurrentSupplyStatus:   string(relation.CurrentSupplyStatus),
		LatestStatusSource:    string(relation.LatestStatusSource),
		LatestStatusAt:        formatTime(relation.LatestStatusAt),
		DishEvaluationSummary: relation.DishEvaluationSummary,
		LocalityFit:           relation.LocalityFit,
		AuthenticityNote:      relation.AuthenticityNote,
		RepeatVisitCount:      relation.RepeatVisitCount,
		EvidenceCount:         relation.EvidenceCount,
		DisputeSummary:        relation.DisputeSummary,
		RiskTags:              relation.RiskTags,
	}
}

func toHunterItem(hunter localfood.Hunter) dto.HunterItem {
	return dto.HunterItem{
		ID:               hunter.ID,
		Name:             hunter.Name,
		HomeRegionID:     hunter.HomeRegionID,
		TrustScore:       hunter.TrustScore,
		DisclosureStatus: hunter.DisclosureStatus,
	}
}

func toSupplySummary(relations []localfood.FoodShop) dto.SupplySummary {
	summary := dto.SupplySummary{PrimaryStatus: string(localfood.SupplyStatusUnknown)}
	var latest time.Time
	statusRank := map[localfood.SupplyStatus]int{
		localfood.SupplyStatusAvailable:    0,
		localfood.SupplyStatusComingSoon:   1,
		localfood.SupplyStatusSoldOutToday: 2,
		localfood.SupplyStatusSeasonEnded:  3,
		localfood.SupplyStatusUnknown:      4,
	}
	primaryRank := 99
	for _, relation := range relations {
		switch relation.CurrentSupplyStatus {
		case localfood.SupplyStatusAvailable:
			summary.AvailableCount++
		case localfood.SupplyStatusComingSoon:
			summary.ComingSoonCount++
		case localfood.SupplyStatusSoldOutToday:
			summary.SoldOutCount++
		case localfood.SupplyStatusSeasonEnded:
			summary.SeasonEndedCount++
		}
		if rank := statusRank[relation.CurrentSupplyStatus]; rank < primaryRank {
			primaryRank = rank
			summary.PrimaryStatus = string(relation.CurrentSupplyStatus)
		}
		if relation.LatestStatusAt.After(latest) {
			latest = relation.LatestStatusAt
		}
	}
	summary.LatestStatusAt = formatTime(latest)
	return summary
}

func toSupplyStatusLogItem(item localfood.SupplyStatusLog) dto.SupplyStatusLogItem {
	return dto.SupplyStatusLogItem{
		ID:         item.ID,
		FoodShopID: item.FoodShopID,
		Status:     string(item.Status),
		SourceType: string(item.SourceType),
		SourceID:   item.SourceID,
		Note:       item.Note,
		CreatedAt:  formatTime(item.CreatedAt),
		ValidUntil: formatOptionalTime(item.ValidUntil),
	}
}

func foodHighlightTags(food localfood.FoodItem) []string {
	items := []string{string(food.Category)}
	if food.SeasonStartMonth > 0 && food.SeasonEndMonth > 0 {
		items = append(items, fmt.Sprintf("%d-%d月", food.SeasonStartMonth, food.SeasonEndMonth))
	}
	return items
}

func formatOptionalTime(value *time.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}
	return formatTime(*value)
}

func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}

func typeRank(value string) int {
	switch value {
	case "food_item":
		return 0
	case "shop":
		return 1
	case "region":
		return 2
	default:
		return 3
	}
}

func parseRequiredTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, fmt.Errorf("time is required")
	}
	return time.Parse(time.RFC3339, value)
}

func parseRecommendation(value string) (localfood.Recommendation, error) {
	switch localfood.Recommendation(strings.TrimSpace(value)) {
	case localfood.RecommendationRecommend:
		return localfood.RecommendationRecommend, nil
	case localfood.RecommendationNeutral:
		return localfood.RecommendationNeutral, nil
	case localfood.RecommendationNotRecommend:
		return localfood.RecommendationNotRecommend, nil
	default:
		return "", fmt.Errorf("recommendation is invalid")
	}
}

func parseSupplyStatus(value string) (localfood.SupplyStatus, error) {
	switch localfood.SupplyStatus(strings.TrimSpace(value)) {
	case localfood.SupplyStatusAvailable:
		return localfood.SupplyStatusAvailable, nil
	case localfood.SupplyStatusComingSoon:
		return localfood.SupplyStatusComingSoon, nil
	case localfood.SupplyStatusSoldOutToday:
		return localfood.SupplyStatusSoldOutToday, nil
	case localfood.SupplyStatusSeasonEnded:
		return localfood.SupplyStatusSeasonEnded, nil
	case localfood.SupplyStatusTemporarilyUnavailable:
		return localfood.SupplyStatusTemporarilyUnavailable, nil
	case localfood.SupplyStatusUnknown:
		return localfood.SupplyStatusUnknown, nil
	default:
		return "", fmt.Errorf("status is invalid")
	}
}

func parseStatusSource(value string) (localfood.StatusSource, error) {
	switch localfood.StatusSource(strings.TrimSpace(value)) {
	case localfood.StatusSourceHunter:
		return localfood.StatusSourceHunter, nil
	case localfood.StatusSourceShopOwner:
		return localfood.StatusSourceShopOwner, nil
	case localfood.StatusSourcePlatformEditor:
		return localfood.StatusSourcePlatformEditor, nil
	default:
		return "", fmt.Errorf("source_type is invalid")
	}
}

func parseProfileTargetType(value string) (localfood.ProfileTargetType, error) {
	switch localfood.ProfileTargetType(strings.TrimSpace(value)) {
	case localfood.ProfileTargetFoodItem:
		return localfood.ProfileTargetFoodItem, nil
	case localfood.ProfileTargetShop:
		return localfood.ProfileTargetShop, nil
	case localfood.ProfileTargetRegion:
		return localfood.ProfileTargetRegion, nil
	default:
		return "", fmt.Errorf("target_type is invalid")
	}
}

func parseSubscriptionType(value string) (localfood.SubscriptionType, error) {
	switch localfood.SubscriptionType(strings.TrimSpace(value)) {
	case localfood.SubscriptionFoodSupplyStatus:
		return localfood.SubscriptionFoodSupplyStatus, nil
	case localfood.SubscriptionShopUpdates:
		return localfood.SubscriptionShopUpdates, nil
	case localfood.SubscriptionRegionSeasonal:
		return localfood.SubscriptionRegionSeasonal, nil
	default:
		return "", fmt.Errorf("subscription_type is invalid")
	}
}

func toShopCertificationItem(cert localfood.ShopCertification) dto.ShopCertificationItem {
	return dto.ShopCertificationItem{
		ID:        cert.ID,
		ShopID:    cert.ShopID,
		Status:    string(cert.Status),
		FeePaid:   cert.FeePaid,
		PaymentID: cert.PaymentID,
		StartedAt: formatTime(cert.StartedAt),
		ExpiresAt: formatTime(cert.ExpiresAt),
		CreatedAt: formatTime(cert.CreatedAt),
		UpdatedAt: formatTime(cert.UpdatedAt),
	}
}

func toShopUpdateItem(update localfood.ShopUpdate) dto.ShopUpdateItem {
	return dto.ShopUpdateItem{
		ID:        update.ID,
		ShopID:    update.ShopID,
		Title:     update.Title,
		Content:   update.Content,
		CreatedAt: formatTime(update.CreatedAt),
		UpdatedAt: formatTime(update.UpdatedAt),
	}
}

func compactStrings(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}
