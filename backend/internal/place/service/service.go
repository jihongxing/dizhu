package service

import (
	"fmt"
	"strings"
	"time"

	"dianzhu/backend/internal/place/dto"
	"dianzhu/backend/internal/place/model"
)

type Repository interface {
	ListViewport(query model.ViewportQuery) []model.Place
	Search(query model.SearchQuery) ([]model.Place, int)
	SearchInsight(query model.SearchQuery, items []model.Place, total int) model.SearchInsight
	FindBySlugOrID(value string) (model.Place, bool)
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) ListViewport(query model.ViewportQuery) []dto.ViewportItem {
	places := s.repository.ListViewport(query)
	items := make([]dto.ViewportItem, 0, len(places))
	for _, place := range places {
		items = append(items, dto.ViewportItem{
			PlaceID:             place.ID,
			PlaceName:           place.Name,
			Category:            place.Category,
			CityCode:            place.CityCode,
			District:            place.District,
			Lat:                 place.Latitude,
			Lng:                 place.Longitude,
			Status:              place.Status,
			Verified:            place.Verified,
			CurrentLordNickname: place.CurrentLordName,
			CurrentGuideText:    place.CurrentGuideText,
			TopTags:             toTagTitles(place.TopTags),
		})
	}
	return items
}

func (s *Service) Search(query model.SearchQuery) dto.SearchResponse {
	places, total := s.repository.Search(query)
	insight := s.repository.SearchInsight(query, places, total)

	return dto.SearchResponse{
		Total:         total,
		Page:          query.Page,
		PageSize:      query.PageSize,
		Items:         toSearchItems(places),
		Suggestions:   toSearchSuggestions(insight.Suggestions),
		DidYouMean:    insight.DidYouMean,
		EmptyHints:    toSearchSuggestions(insight.EmptyHints),
		RecentTerms:   toSearchSuggestions(insight.RecentTerms),
		HotTerms:      toSearchSuggestions(insight.HotTerms),
		ParsedTerms:   insight.ParsedTerms,
		SearchScope:   insight.SearchScope,
		FallbackItems: toSearchItems(insight.FallbackPlaces),
	}
}

func toSearchItems(places []model.Place) []dto.SearchItem {
	items := make([]dto.SearchItem, 0, len(places))
	for _, place := range places {
		items = append(items, dto.SearchItem{
			PlaceID:         place.ID,
			PlaceName:       place.Name,
			Category:        place.Category,
			CityCode:        place.CityCode,
			District:        place.District,
			Status:          place.Status,
			DistanceKM:      place.DistanceKilometers,
			Verified:        place.Verified,
			ImageURL:        place.ImageURL,
			ListNote:        place.ListNote,
			CurrentLord:     place.CurrentLordName,
			MatchReason:     place.SearchReason,
			HighlightTags:   place.SearchHighlights,
			BudgetLevel:     place.DecisionProfile.BudgetLevel,
			AudienceTags:    place.DecisionProfile.AudienceTags,
			LanguageSupport: place.LanguageSupport,
		})
	}
	return items
}

func toSearchSuggestions(items []model.SearchSuggestion) []dto.SearchSuggestion {
	result := make([]dto.SearchSuggestion, 0, len(items))
	for _, item := range items {
		result = append(result, dto.SearchSuggestion{
			Label:  item.Label,
			Value:  item.Value,
			Kind:   item.Kind,
			Reason: item.Reason,
			Count:  item.Count,
		})
	}
	return result
}

func (s *Service) GetDetail(placeIDOrSlug string) (dto.PlaceDetailResponse, bool) {
	place, ok := s.repository.FindBySlugOrID(placeIDOrSlug)
	if !ok {
		return dto.PlaceDetailResponse{}, false
	}

	return dto.PlaceDetailResponse{
		PlaceID:         place.ID,
		Slug:            place.Slug,
		PlaceName:       place.Name,
		Category:        place.Category,
		Subcategory:     place.Subcategory,
		CityCode:        place.CityCode,
		District:        place.District,
		AddressText:     place.AddressText,
		Status:          place.Status,
		Verified:        place.Verified,
		DistanceKM:      place.DistanceKilometers,
		BestFor:         place.BestFor,
		Times:           place.Times,
		ListNote:        place.ListNote,
		OpeningHours:    place.OpeningHours,
		BusinessContent: place.BusinessContent,
		AverageSpend:    place.AverageSpend,
		SignatureItems:  place.SignatureItems,
		MenuItems:       toMenuItems(place.MenuItems),
		Facilities:      place.Facilities,
		LanguageSupport: place.LanguageSupport,
		PaymentOptions:  place.PaymentOptions,
		CurrentPresence: place.CurrentPresence,
		CurrentLord: dto.CurrentLord{
			UserID:   place.CurrentLordID,
			Nickname: place.CurrentLordName,
		},
		CurrentGuide: dto.CurrentGuide{
			GuideID:   place.ID + 5000,
			GuideText: place.CurrentGuideText,
		},
		Images: []dto.PlaceImage{
			{
				ImageID: place.ID + 9000,
				URL:     place.ImageURL,
			},
		},
		Tags:            toPlaceTags(place.TopTags),
		DecisionProfile: toDecisionProfile(place.DecisionProfile),
	}, true
}

func toDecisionProfile(profile model.DecisionProfile) dto.DecisionProfile {
	evidence := make(map[string]dto.EvidenceItem, len(profile.Evidence))
	for key, item := range profile.Evidence {
		sources := make([]dto.EvidenceSource, 0, len(item.Sources))
		for _, source := range item.Sources {
			sources = append(sources, dto.EvidenceSource{
				Type:     source.Type,
				Field:    source.Field,
				Value:    source.Value,
				Tag:      source.Tag,
				NetScore: source.NetScore,
			})
		}
		evidence[key] = dto.EvidenceItem{
			Sources:    sources,
			Confidence: item.Confidence,
		}
	}

	updatedAt := ""
	if !profile.UpdatedAt.IsZero() {
		updatedAt = profile.UpdatedAt.Format(time.RFC3339)
	}

	return dto.DecisionProfile{
		IntentTags:   profile.IntentTags,
		AccessTags:   profile.AccessTags,
		SceneTags:    profile.SceneTags,
		BudgetLevel:  profile.BudgetLevel,
		AudienceTags: profile.AudienceTags,
		TrustScores: dto.TrustScores{
			Consensus:       profile.TrustScores.Consensus,
			Freshness:       profile.TrustScores.Freshness,
			Dispute:         profile.TrustScores.Dispute,
			VerifiedArrival: profile.TrustScores.VerifiedArrival,
			Rising:          profile.TrustScores.Rising,
			Veteran:         profile.TrustScores.Veteran,
			LowDispute:      profile.TrustScores.LowDispute,
		},
		Evidence:     evidence,
		Confidence:   profile.Confidence,
		ReviewStatus: profile.ReviewStatus,
		ReviewFlags:  profile.ReviewFlags,
		UpdatedAt:    updatedAt,
	}
}

func toMenuItems(items []model.MenuItem) []dto.MenuItem {
	next := make([]dto.MenuItem, 0, len(items))
	for _, item := range items {
		next = append(next, dto.MenuItem{
			Name:  item.Name,
			Price: item.Price,
			Note:  item.Note,
		})
	}
	return next
}

func toTagTitles(tags []model.TagSummary) []string {
	items := make([]string, 0, len(tags))
	for _, tag := range tags {
		items = append(items, tag.Title)
	}
	return items
}

func toPlaceTags(tags []model.TagSummary) []dto.PlaceTag {
	items := make([]dto.PlaceTag, 0, len(tags))
	for index, tag := range tags {
		items = append(items, dto.PlaceTag{
			TagID:     int64(7000 + index + 1),
			Dimension: dimensionByIndex(index),
			TagName:   tag.Title,
			Status:    "REINFORCED",
			NetScore:  12.0 - float64(index)*1.3,
		})
	}
	return items
}

func dimensionByIndex(index int) string {
	switch index {
	case 0:
		return "scene"
	case 1:
		return "thing"
	default:
		return "people"
	}
}

func DefaultViewportQuery() model.ViewportQuery {
	return model.ViewportQuery{
		MinLat: 31.15,
		MinLng: 121.38,
		MaxLat: 31.30,
		MaxLng: 121.50,
		Zoom:   13,
	}
}

func ValidateViewportQuery(query model.ViewportQuery) model.ViewportQuery {
	defaults := DefaultViewportQuery()
	if query.MinLat == 0 {
		query.MinLat = defaults.MinLat
	}
	if query.MinLng == 0 {
		query.MinLng = defaults.MinLng
	}
	if query.MaxLat == 0 {
		query.MaxLat = defaults.MaxLat
	}
	if query.MaxLng == 0 {
		query.MaxLng = defaults.MaxLng
	}
	if query.Zoom <= 0 {
		query.Zoom = defaults.Zoom
	}
	query.PlaceDecisionFilters = normalizeDecisionFilters(query.PlaceDecisionFilters)
	return query
}

func ValidateSearchQuery(query model.SearchQuery) model.SearchQuery {
	query.Query = sanitizeSearchQuery(query.Query)
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 || query.PageSize > 50 {
		query.PageSize = 20
	}
	query.PlaceDecisionFilters = normalizeDecisionFilters(query.PlaceDecisionFilters)
	return query
}

func sanitizeSearchQuery(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	var builder strings.Builder
	for _, item := range value {
		if item < 32 {
			continue
		}
		builder.WriteRune(item)
		if builder.Len() >= 120 {
			break
		}
	}
	return strings.TrimSpace(builder.String())
}

func normalizeDecisionFilters(filters model.PlaceDecisionFilters) model.PlaceDecisionFilters {
	if filters.Sort == "" {
		filters.Sort = "consensus"
	}
	return filters
}

func NotFoundMessage(placeID string) string {
	return fmt.Sprintf("place %s not found", placeID)
}
