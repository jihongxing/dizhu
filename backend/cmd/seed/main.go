package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"dianzhu/backend/internal/localfood"
	"dianzhu/backend/internal/shared/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg := config.Load()
	if cfg.PostgresDSN == "" {
		fmt.Fprintln(os.Stderr, "POSTGRES_DSN is required for seed import")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open postgres failed: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	catalog := localfood.DefaultCatalog()
	if err := seedLocalFood(ctx, pool, catalog); err != nil {
		fmt.Fprintf(os.Stderr, "seed local food failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("seeded %d local foods, %d local shops, %d regions\n",
		len(catalog.FoodItems),
		len(catalog.Shops),
		len(catalog.Regions),
	)
}

func seedLocalFood(ctx context.Context, pool *pgxpool.Pool, catalog localfood.Catalog) error {
	for _, item := range catalog.Regions {
		if _, err := pool.Exec(ctx, `
			INSERT INTO local_food_regions (
			  id, name, parent_region_id, region_type, description, food_culture_summary, center_lat, center_lng
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (id) DO UPDATE SET
			  name = EXCLUDED.name,
			  parent_region_id = EXCLUDED.parent_region_id,
			  region_type = EXCLUDED.region_type,
			  description = EXCLUDED.description,
			  food_culture_summary = EXCLUDED.food_culture_summary,
			  center_lat = EXCLUDED.center_lat,
			  center_lng = EXCLUDED.center_lng
		`, item.ID, item.Name, item.ParentRegionID, string(item.RegionType),
			item.Description, item.FoodCultureSummary, item.CenterLat, item.CenterLng); err != nil {
			return fmt.Errorf("region %d: %w", item.ID, err)
		}
	}

	for _, item := range catalog.FoodItems {
		if _, err := pool.Exec(ctx, `
			INSERT INTO local_food_items (
			  id, name, region_id, category, season_start_month, season_end_month,
			  best_months, description, local_reason, common_misunderstandings,
			  status, created_by, verified_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
			ON CONFLICT (id) DO UPDATE SET
			  name = EXCLUDED.name,
			  region_id = EXCLUDED.region_id,
			  category = EXCLUDED.category,
			  season_start_month = EXCLUDED.season_start_month,
			  season_end_month = EXCLUDED.season_end_month,
			  best_months = EXCLUDED.best_months,
			  description = EXCLUDED.description,
			  local_reason = EXCLUDED.local_reason,
			  common_misunderstandings = EXCLUDED.common_misunderstandings,
			  status = EXCLUDED.status,
			  created_by = EXCLUDED.created_by,
			  verified_at = EXCLUDED.verified_at
		`, item.ID, item.Name, item.RegionID, string(item.Category),
			item.SeasonStartMonth, item.SeasonEndMonth, mustJSON(item.BestMonths),
			item.Description, item.LocalReason, mustJSON(item.CommonMisunderstandings),
			string(item.Status), item.CreatedBy, item.VerifiedAt); err != nil {
			return fmt.Errorf("food item %d: %w", item.ID, err)
		}
	}

	for _, item := range catalog.Shops {
		if _, err := pool.Exec(ctx, `
			INSERT INTO local_food_shops (
			  id, legacy_place_id, name, region_id, address, geo_lat, geo_lng,
			  business_hours, price_range, shop_type, status, tourist_risk_level,
			  stability_score, last_verified_at, certification_status, certified_until,
			  can_publish_official_updates
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
			ON CONFLICT (id) DO UPDATE SET
			  legacy_place_id = EXCLUDED.legacy_place_id,
			  name = EXCLUDED.name,
			  region_id = EXCLUDED.region_id,
			  address = EXCLUDED.address,
			  geo_lat = EXCLUDED.geo_lat,
			  geo_lng = EXCLUDED.geo_lng,
			  business_hours = EXCLUDED.business_hours,
			  price_range = EXCLUDED.price_range,
			  shop_type = EXCLUDED.shop_type,
			  status = EXCLUDED.status,
			  tourist_risk_level = EXCLUDED.tourist_risk_level,
			  stability_score = EXCLUDED.stability_score,
			  last_verified_at = EXCLUDED.last_verified_at,
			  certification_status = EXCLUDED.certification_status,
			  certified_until = EXCLUDED.certified_until,
			  can_publish_official_updates = EXCLUDED.can_publish_official_updates
		`, item.ID, item.LegacyPlaceID, item.Name, item.RegionID, item.Address,
			item.GeoLat, item.GeoLng, item.BusinessHours, item.PriceRange,
			item.ShopType, string(item.Status), item.TouristRiskLevel,
			item.StabilityScore, item.LastVerifiedAt, string(item.CertificationStatus),
			item.CertifiedUntil, item.CanPublishOfficialUpdates); err != nil {
			return fmt.Errorf("shop %d: %w", item.ID, err)
		}
	}

	for _, item := range catalog.FoodShops {
		if _, err := pool.Exec(ctx, `
			INSERT INTO local_food_food_shops (
			  id, food_item_id, shop_id, signature_level, supply_type,
			  current_supply_status, latest_status_source, latest_status_at,
			  dish_evaluation_summary, locality_fit, authenticity_note,
			  repeat_visit_count, evidence_count, dispute_summary, risk_tags
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
			ON CONFLICT (id) DO UPDATE SET
			  food_item_id = EXCLUDED.food_item_id,
			  shop_id = EXCLUDED.shop_id,
			  signature_level = EXCLUDED.signature_level,
			  supply_type = EXCLUDED.supply_type,
			  current_supply_status = EXCLUDED.current_supply_status,
			  latest_status_source = EXCLUDED.latest_status_source,
			  latest_status_at = EXCLUDED.latest_status_at,
			  dish_evaluation_summary = EXCLUDED.dish_evaluation_summary,
			  locality_fit = EXCLUDED.locality_fit,
			  authenticity_note = EXCLUDED.authenticity_note,
			  repeat_visit_count = EXCLUDED.repeat_visit_count,
			  evidence_count = EXCLUDED.evidence_count,
			  dispute_summary = EXCLUDED.dispute_summary,
			  risk_tags = EXCLUDED.risk_tags
		`, item.ID, item.FoodItemID, item.ShopID, string(item.SignatureLevel),
			string(item.SupplyType), string(item.CurrentSupplyStatus),
			string(item.LatestStatusSource), item.LatestStatusAt,
			item.DishEvaluationSummary, item.LocalityFit, item.AuthenticityNote,
			item.RepeatVisitCount, item.EvidenceCount, item.DisputeSummary,
			mustJSON(item.RiskTags)); err != nil {
			return fmt.Errorf("food shop %d: %w", item.ID, err)
		}
	}

	for _, item := range catalog.Hunters {
		if _, err := pool.Exec(ctx, `
			INSERT INTO local_food_hunters (
			  id, name, home_region_id, bio, trust_score, verified_regions,
			  contribution_count, disclosure_status
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (id) DO UPDATE SET
			  name = EXCLUDED.name,
			  home_region_id = EXCLUDED.home_region_id,
			  bio = EXCLUDED.bio,
			  trust_score = EXCLUDED.trust_score,
			  verified_regions = EXCLUDED.verified_regions,
			  contribution_count = EXCLUDED.contribution_count,
			  disclosure_status = EXCLUDED.disclosure_status
		`, item.ID, item.Name, item.HomeRegionID, item.Bio, item.TrustScore,
			mustJSON(item.VerifiedRegions), item.ContributionCount,
			item.DisclosureStatus); err != nil {
			return fmt.Errorf("hunter %d: %w", item.ID, err)
		}
	}

	for _, item := range catalog.Evidence {
		if _, err := pool.Exec(ctx, `
			INSERT INTO local_food_evidence (
			  id, hunter_id, food_item_id, shop_id, visited_at, posted_at, photos,
			  ordered_items, price_paid, recommendation, reason, locality_comment,
			  tourist_comment, status_observed, is_repeat_visit
			) OVERRIDING SYSTEM VALUE
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
			ON CONFLICT (id) DO UPDATE SET
			  hunter_id = EXCLUDED.hunter_id,
			  food_item_id = EXCLUDED.food_item_id,
			  shop_id = EXCLUDED.shop_id,
			  visited_at = EXCLUDED.visited_at,
			  posted_at = EXCLUDED.posted_at,
			  photos = EXCLUDED.photos,
			  ordered_items = EXCLUDED.ordered_items,
			  price_paid = EXCLUDED.price_paid,
			  recommendation = EXCLUDED.recommendation,
			  reason = EXCLUDED.reason,
			  locality_comment = EXCLUDED.locality_comment,
			  tourist_comment = EXCLUDED.tourist_comment,
			  status_observed = EXCLUDED.status_observed,
			  is_repeat_visit = EXCLUDED.is_repeat_visit
		`, item.ID, item.HunterID, item.FoodItemID, item.ShopID, item.VisitedAt,
			item.PostedAt, mustJSON(item.Photos), mustJSON(item.OrderedItems),
			item.PricePaid, string(item.Recommendation), item.Reason,
			item.LocalityComment, item.TouristComment, string(item.StatusObserved),
			item.IsRepeatVisit); err != nil {
			return fmt.Errorf("evidence %d: %w", item.ID, err)
		}
	}

	for _, item := range catalog.SupplyStatusLogs {
		if _, err := pool.Exec(ctx, `
			INSERT INTO local_food_supply_status_logs (
			  id, food_shop_id, status, source_type, source_id, note, created_at, valid_until
			) OVERRIDING SYSTEM VALUE
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (id) DO UPDATE SET
			  food_shop_id = EXCLUDED.food_shop_id,
			  status = EXCLUDED.status,
			  source_type = EXCLUDED.source_type,
			  source_id = EXCLUDED.source_id,
			  note = EXCLUDED.note,
			  created_at = EXCLUDED.created_at,
			  valid_until = EXCLUDED.valid_until
		`, item.ID, item.FoodShopID, string(item.Status), string(item.SourceType),
			item.SourceID, item.Note, item.CreatedAt, item.ValidUntil); err != nil {
			return fmt.Errorf("supply status log %d: %w", item.ID, err)
		}
	}

	for _, item := range catalog.DiscoveryLeads {
		if _, err := pool.Exec(ctx, `
			INSERT INTO local_food_discovery_leads (
			  id, region_id, lead_type, food_item_id, shop_id, food_shop_id,
			  source_type, source_id, title, body, verification_status,
			  happened_at, created_at
			) OVERRIDING SYSTEM VALUE
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
			ON CONFLICT (id) DO UPDATE SET
			  region_id = EXCLUDED.region_id,
			  lead_type = EXCLUDED.lead_type,
			  food_item_id = EXCLUDED.food_item_id,
			  shop_id = EXCLUDED.shop_id,
			  food_shop_id = EXCLUDED.food_shop_id,
			  source_type = EXCLUDED.source_type,
			  source_id = EXCLUDED.source_id,
			  title = EXCLUDED.title,
			  body = EXCLUDED.body,
			  verification_status = EXCLUDED.verification_status,
			  happened_at = EXCLUDED.happened_at,
			  created_at = EXCLUDED.created_at
		`, item.ID, item.RegionID, string(item.LeadType), nullableID(item.FoodItemID),
			nullableID(item.ShopID), nullableID(item.FoodShopID), string(item.SourceType),
			item.SourceID, item.Title, item.Body, string(item.VerificationStatus),
			item.HappenedAt, item.CreatedAt); err != nil {
			return fmt.Errorf("discovery lead %d: %w", item.ID, err)
		}
	}

	for _, item := range catalog.SavedItems {
		if _, err := pool.Exec(ctx, `
			INSERT INTO local_food_saved_items (id, user_id, target_type, target_id, created_at)
			OVERRIDING SYSTEM VALUE
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (user_id, target_type, target_id) DO UPDATE SET
			  created_at = EXCLUDED.created_at
		`, item.ID, item.UserID, string(item.TargetType), item.TargetID,
			item.CreatedAt); err != nil {
			return fmt.Errorf("saved item %d: %w", item.ID, err)
		}
	}

	for _, item := range catalog.Subscriptions {
		if _, err := pool.Exec(ctx, `
			INSERT INTO local_food_subscriptions (
			  id, user_id, subscription_type, target_type, target_id,
			  notify_channel, status, created_at
			) OVERRIDING SYSTEM VALUE
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (user_id, subscription_type, target_type, target_id) DO UPDATE SET
			  notify_channel = EXCLUDED.notify_channel,
			  status = EXCLUDED.status,
			  created_at = EXCLUDED.created_at
		`, item.ID, item.UserID, string(item.SubscriptionType),
			string(item.TargetType), item.TargetID, item.NotifyChannel, item.Status,
			item.CreatedAt); err != nil {
			return fmt.Errorf("subscription %d: %w", item.ID, err)
		}
	}

	for _, table := range []string{
		"local_food_evidence",
		"local_food_supply_status_logs",
		"local_food_saved_items",
		"local_food_subscriptions",
		"local_food_discovery_leads",
	} {
		if _, err := pool.Exec(ctx, `
			SELECT setval(
			  pg_get_serial_sequence($1, 'id'),
			  COALESCE((SELECT MAX(id) FROM `+table+`), 1)
			)
		`, table); err != nil {
			return fmt.Errorf("advance identity for %s: %w", table, err)
		}
	}

	return nil
}

func nullableID(value int64) any {
	if value <= 0 {
		return nil
	}
	return value
}

func mustJSON(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}
