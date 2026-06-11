package repository

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"dianzhu/backend/internal/localfood"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) ListRegions() []localfood.Region {
	rows, err := r.pool.Query(context.Background(), `
		SELECT id, name, parent_region_id, region_type, description, food_culture_summary, center_lat, center_lng
		FROM local_food_regions
		ORDER BY id
	`)
	if err != nil {
		return []localfood.Region{}
	}
	defer rows.Close()

	items := make([]localfood.Region, 0)
	for rows.Next() {
		if item, ok := scanRegion(rows); ok {
			items = append(items, item)
		}
	}
	return items
}

func (r *PostgresRepository) FindRegion(regionID int64) (localfood.Region, bool) {
	row := r.pool.QueryRow(context.Background(), `
		SELECT id, name, parent_region_id, region_type, description, food_culture_summary, center_lat, center_lng
		FROM local_food_regions
		WHERE id = $1
	`, regionID)
	return scanRegion(row)
}

func (r *PostgresRepository) ListFoodsByRegion(regionID int64) []localfood.FoodItem {
	rows, err := r.pool.Query(context.Background(), foodSelectSQL()+`
		WHERE region_id = $1
		ORDER BY id
	`, regionID)
	if err != nil {
		return []localfood.FoodItem{}
	}
	defer rows.Close()
	return scanFoods(rows)
}

func (r *PostgresRepository) FindFood(foodID int64) (localfood.FoodItem, bool) {
	row := r.pool.QueryRow(context.Background(), foodSelectSQL()+`
		WHERE id = $1
	`, foodID)
	return scanFood(row)
}

func (r *PostgresRepository) ListFoodShopsByFood(foodID int64) []localfood.FoodShop {
	rows, err := r.pool.Query(context.Background(), foodShopSelectSQL()+`
		WHERE food_item_id = $1
		ORDER BY
		  CASE signature_level
		    WHEN 'must_try' THEN 0
		    WHEN 'recommended' THEN 1
		    WHEN 'optional' THEN 2
		    ELSE 3
		  END,
		  id
	`, foodID)
	if err != nil {
		return []localfood.FoodShop{}
	}
	defer rows.Close()
	return scanFoodShops(rows)
}

func (r *PostgresRepository) ListFoodShopsByShop(shopID int64) []localfood.FoodShop {
	rows, err := r.pool.Query(context.Background(), foodShopSelectSQL()+`
		WHERE shop_id = $1
		ORDER BY
		  CASE signature_level
		    WHEN 'must_try' THEN 0
		    WHEN 'recommended' THEN 1
		    WHEN 'optional' THEN 2
		    ELSE 3
		  END,
		  id
	`, shopID)
	if err != nil {
		return []localfood.FoodShop{}
	}
	defer rows.Close()
	return scanFoodShops(rows)
}

func (r *PostgresRepository) FindShop(shopID int64) (localfood.Shop, bool) {
	row := r.pool.QueryRow(context.Background(), shopSelectSQL()+`
		WHERE id = $1
	`, shopID)
	return scanShop(row)
}

func (r *PostgresRepository) ListEvidenceByFood(foodID int64) []localfood.Evidence {
	rows, err := r.pool.Query(context.Background(), evidenceSelectSQL()+`
		WHERE food_item_id = $1
		ORDER BY posted_at DESC
	`, foodID)
	if err != nil {
		return []localfood.Evidence{}
	}
	defer rows.Close()
	return scanEvidenceItems(rows)
}

func (r *PostgresRepository) ListEvidenceByShop(shopID int64) []localfood.Evidence {
	rows, err := r.pool.Query(context.Background(), evidenceSelectSQL()+`
		WHERE shop_id = $1
		ORDER BY posted_at DESC
	`, shopID)
	if err != nil {
		return []localfood.Evidence{}
	}
	defer rows.Close()
	return scanEvidenceItems(rows)
}

func (r *PostgresRepository) ListRecentEvidence(limit int) []localfood.Evidence {
	query := evidenceSelectSQL() + `
		ORDER BY posted_at DESC
	`
	args := []any{}
	if limit > 0 {
		query += ` LIMIT $1`
		args = append(args, limit)
	}
	rows, err := r.pool.Query(context.Background(), query, args...)
	if err != nil {
		return []localfood.Evidence{}
	}
	defer rows.Close()
	return scanEvidenceItems(rows)
}

func (r *PostgresRepository) ListDiscoveryLeads(regionID int64, leadType string, limit int) []localfood.DiscoveryLead {
	query := discoveryLeadSelectSQL()
	clauses := make([]string, 0, 2)
	args := make([]any, 0, 3)
	if regionID > 0 {
		args = append(args, regionID)
		clauses = append(clauses, "region_id = $"+itoa(len(args)))
	}
	leadType = strings.TrimSpace(leadType)
	if leadType != "" {
		args = append(args, leadType)
		clauses = append(clauses, "lead_type = $"+itoa(len(args)))
	}
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY created_at DESC, id DESC"
	if limit > 0 {
		args = append(args, limit)
		query += " LIMIT $" + itoa(len(args))
	}
	rows, err := r.pool.Query(context.Background(), query, args...)
	if err != nil {
		return []localfood.DiscoveryLead{}
	}
	defer rows.Close()
	return scanDiscoveryLeads(rows)
}

func (r *PostgresRepository) AddDiscoveryLead(lead localfood.DiscoveryLead) localfood.DiscoveryLead {
	if lead.HappenedAt.IsZero() {
		lead.HappenedAt = time.Now().UTC()
	}
	if lead.CreatedAt.IsZero() {
		lead.CreatedAt = time.Now().UTC()
	}
	if lead.VerificationStatus == "" {
		lead.VerificationStatus = localfood.DiscoveryLeadPending
	}
	foodItemID := nullableInt64(lead.FoodItemID)
	shopID := nullableInt64(lead.ShopID)
	foodShopID := nullableInt64(lead.FoodShopID)
	query := `
		INSERT INTO local_food_discovery_leads (
		  region_id, lead_type, food_item_id, shop_id, food_shop_id,
		  source_type, source_id, title, body, verification_status, happened_at, created_at
		) VALUES (
		  $1, $2, $3, $4, $5,
		  $6, $7, $8, $9, $10, $11, $12
		)
		RETURNING id
	`
	args := []any{lead.RegionID, string(lead.LeadType), foodItemID, shopID, foodShopID,
		string(lead.SourceType), lead.SourceID, lead.Title, lead.Body,
		string(lead.VerificationStatus), lead.HappenedAt, lead.CreatedAt}
	if lead.ID > 0 {
		query = `
			INSERT INTO local_food_discovery_leads (
			  id, region_id, lead_type, food_item_id, shop_id, food_shop_id,
			  source_type, source_id, title, body, verification_status, happened_at, created_at
			) VALUES (
			  $1, $2, $3, $4, $5, $6,
			  $7, $8, $9, $10, $11, $12, $13
			)
			RETURNING id
		`
		args = append([]any{lead.ID}, args...)
	}
	if err := r.pool.QueryRow(context.Background(), query, args...).Scan(&lead.ID); err != nil {
		return localfood.DiscoveryLead{}
	}
	return lead
}

func (r *PostgresRepository) FindHunter(hunterID int64) (localfood.Hunter, bool) {
	row := r.pool.QueryRow(context.Background(), `
		SELECT id, name, home_region_id, bio, trust_score, verified_regions,
		  contribution_count, disclosure_status
		FROM local_food_hunters
		WHERE id = $1
	`, hunterID)
	return scanHunter(row)
}

func (r *PostgresRepository) Search(query string) []SearchResult {
	query = strings.TrimSpace(query)
	if query == "" {
		return []SearchResult{}
	}
	pattern := "%" + strings.ToLower(query) + "%"
	results := make([]SearchResult, 0)

	foods, err := r.pool.Query(context.Background(), foodSelectSQL()+`
		WHERE LOWER(name) LIKE $1 OR LOWER(description) LIKE $1 OR LOWER(local_reason) LIKE $1
		ORDER BY id
	`, pattern)
	if err == nil {
		for _, item := range scanFoods(foods) {
			results = append(results, SearchResult{
				Type:   "food_item",
				ID:     item.ID,
				Label:  item.Name,
				Source: item,
			})
		}
		foods.Close()
	}

	shops, err := r.pool.Query(context.Background(), shopSelectSQL()+`
		WHERE LOWER(name) LIKE $1 OR LOWER(address) LIKE $1 OR LOWER(shop_type) LIKE $1
		ORDER BY id
	`, pattern)
	if err == nil {
		for shops.Next() {
			if item, ok := scanShop(shops); ok {
				results = append(results, SearchResult{
					Type:   "shop",
					ID:     item.ID,
					Label:  item.Name,
					Source: item,
				})
			}
		}
		shops.Close()
	}

	regions, err := r.pool.Query(context.Background(), `
		SELECT id, name, parent_region_id, region_type, description, food_culture_summary, center_lat, center_lng
		FROM local_food_regions
		WHERE LOWER(name) LIKE $1 OR LOWER(food_culture_summary) LIKE $1
		ORDER BY id
	`, pattern)
	if err == nil {
		for regions.Next() {
			if item, ok := scanRegion(regions); ok {
				results = append(results, SearchResult{
					Type:   "region",
					ID:     item.ID,
					Label:  item.Name,
					Source: item,
				})
			}
		}
		regions.Close()
	}

	return results
}

func (r *PostgresRepository) FindFoodShop(foodShopID int64) (localfood.FoodShop, bool) {
	row := r.pool.QueryRow(context.Background(), foodShopSelectSQL()+`
		WHERE id = $1
	`, foodShopID)
	return scanFoodShop(row)
}

func (r *PostgresRepository) FindFoodShopByFoodAndShop(foodID int64, shopID int64) (localfood.FoodShop, bool) {
	row := r.pool.QueryRow(context.Background(), foodShopSelectSQL()+`
		WHERE food_item_id = $1 AND shop_id = $2
	`, foodID, shopID)
	return scanFoodShop(row)
}

func (r *PostgresRepository) AddEvidence(evidence localfood.Evidence) localfood.Evidence {
	if evidence.PostedAt.IsZero() {
		evidence.PostedAt = time.Now().UTC()
	}
	photos := mustJSON(evidence.Photos)
	orderedItems := mustJSON(evidence.OrderedItems)
	query := `
		INSERT INTO local_food_evidence (
		  hunter_id, food_item_id, shop_id, visited_at, posted_at, photos,
		  ordered_items, price_paid, recommendation, reason, locality_comment,
		  tourist_comment, status_observed, is_repeat_visit
		) VALUES (
		  $1, $2, $3, $4, $5, $6,
		  $7, $8, $9, $10, $11,
		  $12, $13, $14
		)
		RETURNING id
	`
	args := []any{evidence.HunterID, evidence.FoodItemID, evidence.ShopID,
		evidence.VisitedAt, evidence.PostedAt, photos, orderedItems, evidence.PricePaid,
		string(evidence.Recommendation), evidence.Reason, evidence.LocalityComment,
		evidence.TouristComment, string(evidence.StatusObserved), evidence.IsRepeatVisit}
	if evidence.ID > 0 {
		query = `
			INSERT INTO local_food_evidence (
			  id, hunter_id, food_item_id, shop_id, visited_at, posted_at, photos,
			  ordered_items, price_paid, recommendation, reason, locality_comment,
			  tourist_comment, status_observed, is_repeat_visit
			) VALUES (
			  $1, $2, $3, $4, $5, $6, $7,
			  $8, $9, $10, $11, $12,
			  $13, $14, $15
			)
			RETURNING id
		`
		args = append([]any{evidence.ID}, args...)
	}
	if err := r.pool.QueryRow(context.Background(), query, args...).Scan(&evidence.ID); err != nil {
		return localfood.Evidence{}
	}
	return evidence
}

func (r *PostgresRepository) AddSupplyStatusLog(log localfood.SupplyStatusLog) (localfood.SupplyStatusLog, bool) {
	ctx := context.Background()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return localfood.SupplyStatusLog{}, false
	}
	defer tx.Rollback(ctx)

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM local_food_food_shops WHERE id = $1)`, log.FoodShopID).Scan(&exists); err != nil || !exists {
		return localfood.SupplyStatusLog{}, false
	}
	if log.CreatedAt.IsZero() {
		log.CreatedAt = time.Now().UTC()
	}
	query := `
		INSERT INTO local_food_supply_status_logs (
		  food_shop_id, status, source_type, source_id, note, created_at, valid_until
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`
	args := []any{log.FoodShopID, string(log.Status), string(log.SourceType),
		log.SourceID, log.Note, log.CreatedAt, log.ValidUntil}
	if log.ID > 0 {
		query = `
			INSERT INTO local_food_supply_status_logs (
			  id, food_shop_id, status, source_type, source_id, note, created_at, valid_until
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id
		`
		args = append([]any{log.ID}, args...)
	}
	if err := tx.QueryRow(ctx, query, args...).Scan(&log.ID); err != nil {
		return localfood.SupplyStatusLog{}, false
	}
	if _, err := tx.Exec(ctx, `
		UPDATE local_food_food_shops
		SET current_supply_status = $1,
		    latest_status_source = $2,
		    latest_status_at = $3
		WHERE id = $4
	`, string(log.Status), string(log.SourceType), log.CreatedAt, log.FoodShopID); err != nil {
		return localfood.SupplyStatusLog{}, false
	}
	if err := tx.Commit(ctx); err != nil {
		return localfood.SupplyStatusLog{}, false
	}
	return log, true
}

func (r *PostgresRepository) ListSavedItems(userID int64) []localfood.SavedItem {
	rows, err := r.pool.Query(context.Background(), `
		SELECT id, user_id, target_type, target_id, created_at
		FROM local_food_saved_items
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return []localfood.SavedItem{}
	}
	defer rows.Close()
	items := make([]localfood.SavedItem, 0)
	for rows.Next() {
		if item, ok := scanSavedItem(rows); ok {
			items = append(items, item)
		}
	}
	return items
}

func (r *PostgresRepository) IsSavedItem(userID int64, targetType localfood.ProfileTargetType, targetID int64) bool {
	var exists bool
	err := r.pool.QueryRow(context.Background(), `
		SELECT EXISTS(
		  SELECT 1 FROM local_food_saved_items
		  WHERE user_id = $1 AND target_type = $2 AND target_id = $3
		)
	`, userID, string(targetType), targetID).Scan(&exists)
	return err == nil && exists
}

func (r *PostgresRepository) SaveItem(userID int64, targetType localfood.ProfileTargetType, targetID int64) localfood.SavedItem {
	item := localfood.SavedItem{
		UserID:     userID,
		TargetType: targetType,
		TargetID:   targetID,
		CreatedAt:  time.Now().UTC(),
	}
	row := r.pool.QueryRow(context.Background(), `
		INSERT INTO local_food_saved_items (user_id, target_type, target_id, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, target_type, target_id) DO UPDATE SET
		  user_id = EXCLUDED.user_id
		RETURNING id, user_id, target_type, target_id, created_at
	`, item.UserID, string(item.TargetType), item.TargetID, item.CreatedAt)
	if saved, ok := scanSavedItem(row); ok {
		return saved
	}
	return localfood.SavedItem{}
}

func (r *PostgresRepository) UnsaveItem(userID int64, targetType localfood.ProfileTargetType, targetID int64) bool {
	tag, err := r.pool.Exec(context.Background(), `
		DELETE FROM local_food_saved_items
		WHERE user_id = $1 AND target_type = $2 AND target_id = $3
	`, userID, string(targetType), targetID)
	return err == nil && tag.RowsAffected() > 0
}

func (r *PostgresRepository) ListSubscriptions(userID int64) []localfood.Subscription {
	rows, err := r.pool.Query(context.Background(), `
		SELECT id, user_id, subscription_type, target_type, target_id, notify_channel, status, created_at
		FROM local_food_subscriptions
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return []localfood.Subscription{}
	}
	defer rows.Close()
	items := make([]localfood.Subscription, 0)
	for rows.Next() {
		if item, ok := scanSubscription(rows); ok {
			items = append(items, item)
		}
	}
	return items
}

func (r *PostgresRepository) CreateSubscription(subscription localfood.Subscription) localfood.Subscription {
	if subscription.CreatedAt.IsZero() {
		subscription.CreatedAt = time.Now().UTC()
	}
	if subscription.Status == "" {
		subscription.Status = "active"
	}
	row := r.pool.QueryRow(context.Background(), `
		INSERT INTO local_food_subscriptions (
		  user_id, subscription_type, target_type, target_id, notify_channel, status, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id, subscription_type, target_type, target_id) DO UPDATE SET
		  notify_channel = EXCLUDED.notify_channel
		RETURNING id, user_id, subscription_type, target_type, target_id, notify_channel, status, created_at
	`, subscription.UserID, string(subscription.SubscriptionType),
		string(subscription.TargetType), subscription.TargetID, subscription.NotifyChannel,
		subscription.Status, subscription.CreatedAt)
	if item, ok := scanSubscription(row); ok {
		return item
	}
	return localfood.Subscription{}
}

func (r *PostgresRepository) ListShopCertificationsByShop(shopID int64) []localfood.ShopCertification {
	rows, err := r.pool.Query(context.Background(), `
		SELECT id, shop_id, status, fee_paid, payment_id, started_at, expires_at, created_at, updated_at
		FROM local_food_shop_certifications
		WHERE shop_id = $1
		ORDER BY created_at DESC
	`, shopID)
	if err != nil {
		return []localfood.ShopCertification{}
	}
	defer rows.Close()
	items := make([]localfood.ShopCertification, 0)
	for rows.Next() {
		var item localfood.ShopCertification
		if err := rows.Scan(&item.ID, &item.ShopID, &item.Status, &item.FeePaid,
			&item.PaymentID, &item.StartedAt, &item.ExpiresAt, &item.CreatedAt, &item.UpdatedAt); err == nil {
			items = append(items, item)
		}
	}
	return items
}

func (r *PostgresRepository) AddShopCertification(cert localfood.ShopCertification) localfood.ShopCertification {
	if cert.StartedAt.IsZero() {
		cert.StartedAt = time.Now().UTC()
	}
	if cert.CreatedAt.IsZero() {
		cert.CreatedAt = cert.StartedAt
	}
	if cert.UpdatedAt.IsZero() {
		cert.UpdatedAt = cert.StartedAt
	}
	query := `
		INSERT INTO local_food_shop_certifications (
		  shop_id, status, fee_paid, payment_id, started_at, expires_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, shop_id, status, fee_paid, payment_id, started_at, expires_at, created_at, updated_at
	`
	row := r.pool.QueryRow(context.Background(), query,
		cert.ShopID, cert.Status, cert.FeePaid, cert.PaymentID,
		cert.StartedAt, cert.ExpiresAt, cert.CreatedAt, cert.UpdatedAt)
	var item localfood.ShopCertification
	if err := row.Scan(&item.ID, &item.ShopID, &item.Status, &item.FeePaid,
		&item.PaymentID, &item.StartedAt, &item.ExpiresAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return localfood.ShopCertification{}
	}
	return item
}

func (r *PostgresRepository) ListShopUpdatesByShop(shopID int64) []localfood.ShopUpdate {
	rows, err := r.pool.Query(context.Background(), `
		SELECT id, shop_id, title, content, created_at, updated_at
		FROM local_food_shop_updates
		WHERE shop_id = $1
		ORDER BY created_at DESC
	`, shopID)
	if err != nil {
		return []localfood.ShopUpdate{}
	}
	defer rows.Close()
	items := make([]localfood.ShopUpdate, 0)
	for rows.Next() {
		var item localfood.ShopUpdate
		if err := rows.Scan(&item.ID, &item.ShopID, &item.Title, &item.Content,
			&item.CreatedAt, &item.UpdatedAt); err == nil {
			items = append(items, item)
		}
	}
	return items
}

func (r *PostgresRepository) AddShopUpdate(update localfood.ShopUpdate) localfood.ShopUpdate {
	if update.CreatedAt.IsZero() {
		update.CreatedAt = time.Now().UTC()
	}
	if update.UpdatedAt.IsZero() {
		update.UpdatedAt = update.CreatedAt
	}
	query := `
		INSERT INTO local_food_shop_updates (
		  shop_id, title, content, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5)
		RETURNING id, shop_id, title, content, created_at, updated_at
	`
	row := r.pool.QueryRow(context.Background(), query,
		update.ShopID, update.Title, update.Content, update.CreatedAt, update.UpdatedAt)
	var item localfood.ShopUpdate
	if err := row.Scan(&item.ID, &item.ShopID, &item.Title, &item.Content,
		&item.CreatedAt, &item.UpdatedAt); err != nil {
		return localfood.ShopUpdate{}
	}
	return item
}

func (r *PostgresRepository) DeleteSubscription(userID int64, subscriptionID int64) bool {
	tag, err := r.pool.Exec(context.Background(), `
		DELETE FROM local_food_subscriptions
		WHERE user_id = $1 AND id = $2
	`, userID, subscriptionID)
	return err == nil && tag.RowsAffected() > 0
}

type rowScanner interface {
	Scan(dest ...any) error
}

func foodSelectSQL() string {
	return `
		SELECT id, name, region_id, category, season_start_month, season_end_month,
		  best_months, description, local_reason, common_misunderstandings,
		  status, created_by, verified_at
		FROM local_food_items
	`
}

func shopSelectSQL() string {
	return `
		SELECT id, legacy_place_id, name, region_id, address, geo_lat, geo_lng,
		  business_hours, price_range, shop_type, status, tourist_risk_level,
		  stability_score, last_verified_at, certification_status, certified_until,
		  can_publish_official_updates
		FROM local_food_shops
	`
}

func foodShopSelectSQL() string {
	return `
		SELECT id, food_item_id, shop_id, signature_level, supply_type,
		  current_supply_status, latest_status_source, latest_status_at,
		  dish_evaluation_summary, locality_fit, authenticity_note,
		  repeat_visit_count, evidence_count, dispute_summary, risk_tags
		FROM local_food_food_shops
	`
}

func evidenceSelectSQL() string {
	return `
		SELECT id, hunter_id, food_item_id, shop_id, visited_at, posted_at,
		  photos, ordered_items, price_paid, recommendation, reason,
		  locality_comment, tourist_comment, status_observed, is_repeat_visit
		FROM local_food_evidence
	`
}

func discoveryLeadSelectSQL() string {
	return `
		SELECT id, region_id, lead_type, COALESCE(food_item_id, 0), COALESCE(shop_id, 0), COALESCE(food_shop_id, 0),
		  source_type, source_id, title, body, verification_status, happened_at, created_at
		FROM local_food_discovery_leads
	`
}

func scanRegion(row rowScanner) (localfood.Region, bool) {
	var item localfood.Region
	var regionType string
	if err := row.Scan(&item.ID, &item.Name, &item.ParentRegionID, &regionType,
		&item.Description, &item.FoodCultureSummary, &item.CenterLat, &item.CenterLng); err != nil {
		return localfood.Region{}, false
	}
	item.RegionType = localfood.RegionType(regionType)
	return item, true
}

func scanFood(row rowScanner) (localfood.FoodItem, bool) {
	var item localfood.FoodItem
	var category, status string
	var bestMonths, commonMisunderstandings []byte
	if err := row.Scan(&item.ID, &item.Name, &item.RegionID, &category,
		&item.SeasonStartMonth, &item.SeasonEndMonth, &bestMonths,
		&item.Description, &item.LocalReason, &commonMisunderstandings,
		&status, &item.CreatedBy, &item.VerifiedAt); err != nil {
		return localfood.FoodItem{}, false
	}
	item.Category = localfood.FoodCategory(category)
	item.Status = localfood.FoodStatus(status)
	item.BestMonths = decodeIntSlice(bestMonths)
	item.CommonMisunderstandings = decodeStringSlice(commonMisunderstandings)
	return item, true
}

func scanFoods(rows pgx.Rows) []localfood.FoodItem {
	defer rows.Close()
	items := make([]localfood.FoodItem, 0)
	for rows.Next() {
		if item, ok := scanFood(rows); ok {
			items = append(items, item)
		}
	}
	return items
}

func scanShop(row rowScanner) (localfood.Shop, bool) {
	var item localfood.Shop
	var status, certificationStatus string
	if err := row.Scan(&item.ID, &item.LegacyPlaceID, &item.Name, &item.RegionID,
		&item.Address, &item.GeoLat, &item.GeoLng, &item.BusinessHours,
		&item.PriceRange, &item.ShopType, &status, &item.TouristRiskLevel,
		&item.StabilityScore, &item.LastVerifiedAt, &certificationStatus,
		&item.CertifiedUntil, &item.CanPublishOfficialUpdates); err != nil {
		return localfood.Shop{}, false
	}
	item.Status = localfood.ShopStatus(status)
	item.CertificationStatus = localfood.CertificationStatus(certificationStatus)
	return item, true
}

func scanFoodShop(row rowScanner) (localfood.FoodShop, bool) {
	var item localfood.FoodShop
	var signatureLevel, supplyType, supplyStatus, statusSource string
	var riskTags []byte
	if err := row.Scan(&item.ID, &item.FoodItemID, &item.ShopID, &signatureLevel,
		&supplyType, &supplyStatus, &statusSource, &item.LatestStatusAt,
		&item.DishEvaluationSummary, &item.LocalityFit, &item.AuthenticityNote,
		&item.RepeatVisitCount, &item.EvidenceCount, &item.DisputeSummary, &riskTags); err != nil {
		return localfood.FoodShop{}, false
	}
	item.SignatureLevel = localfood.SignatureLevel(signatureLevel)
	item.SupplyType = localfood.SupplyType(supplyType)
	item.CurrentSupplyStatus = localfood.SupplyStatus(supplyStatus)
	item.LatestStatusSource = localfood.StatusSource(statusSource)
	item.RiskTags = decodeStringSlice(riskTags)
	return item, true
}

func scanFoodShops(rows pgx.Rows) []localfood.FoodShop {
	defer rows.Close()
	items := make([]localfood.FoodShop, 0)
	for rows.Next() {
		if item, ok := scanFoodShop(rows); ok {
			items = append(items, item)
		}
	}
	return items
}

func scanHunter(row rowScanner) (localfood.Hunter, bool) {
	var item localfood.Hunter
	var verifiedRegions []byte
	if err := row.Scan(&item.ID, &item.Name, &item.HomeRegionID, &item.Bio,
		&item.TrustScore, &verifiedRegions, &item.ContributionCount,
		&item.DisclosureStatus); err != nil {
		return localfood.Hunter{}, false
	}
	item.VerifiedRegions = decodeInt64Slice(verifiedRegions)
	return item, true
}

func scanEvidence(row rowScanner) (localfood.Evidence, bool) {
	var item localfood.Evidence
	var photos, orderedItems []byte
	var recommendation, statusObserved string
	if err := row.Scan(&item.ID, &item.HunterID, &item.FoodItemID, &item.ShopID,
		&item.VisitedAt, &item.PostedAt, &photos, &orderedItems, &item.PricePaid,
		&recommendation, &item.Reason, &item.LocalityComment, &item.TouristComment,
		&statusObserved, &item.IsRepeatVisit); err != nil {
		return localfood.Evidence{}, false
	}
	item.Photos = decodeStringSlice(photos)
	item.OrderedItems = decodeStringSlice(orderedItems)
	item.Recommendation = localfood.Recommendation(recommendation)
	item.StatusObserved = localfood.SupplyStatus(statusObserved)
	return item, true
}

func scanEvidenceItems(rows pgx.Rows) []localfood.Evidence {
	defer rows.Close()
	items := make([]localfood.Evidence, 0)
	for rows.Next() {
		if item, ok := scanEvidence(rows); ok {
			items = append(items, item)
		}
	}
	return items
}

func scanDiscoveryLead(row rowScanner) (localfood.DiscoveryLead, bool) {
	var item localfood.DiscoveryLead
	var leadType, sourceType, verificationStatus string
	if err := row.Scan(&item.ID, &item.RegionID, &leadType, &item.FoodItemID,
		&item.ShopID, &item.FoodShopID, &sourceType, &item.SourceID,
		&item.Title, &item.Body, &verificationStatus, &item.HappenedAt,
		&item.CreatedAt); err != nil {
		return localfood.DiscoveryLead{}, false
	}
	item.LeadType = localfood.DiscoveryLeadType(leadType)
	item.SourceType = localfood.DiscoveryLeadSourceType(sourceType)
	item.VerificationStatus = localfood.DiscoveryLeadVerificationStatus(verificationStatus)
	return item, true
}

func scanDiscoveryLeads(rows pgx.Rows) []localfood.DiscoveryLead {
	defer rows.Close()
	items := make([]localfood.DiscoveryLead, 0)
	for rows.Next() {
		if item, ok := scanDiscoveryLead(rows); ok {
			items = append(items, item)
		}
	}
	return items
}

func scanSavedItem(row rowScanner) (localfood.SavedItem, bool) {
	var item localfood.SavedItem
	var targetType string
	if err := row.Scan(&item.ID, &item.UserID, &targetType, &item.TargetID,
		&item.CreatedAt); err != nil {
		return localfood.SavedItem{}, false
	}
	item.TargetType = localfood.ProfileTargetType(targetType)
	return item, true
}

func scanSubscription(row rowScanner) (localfood.Subscription, bool) {
	var item localfood.Subscription
	var subscriptionType, targetType string
	if err := row.Scan(&item.ID, &item.UserID, &subscriptionType, &targetType,
		&item.TargetID, &item.NotifyChannel, &item.Status, &item.CreatedAt); err != nil {
		return localfood.Subscription{}, false
	}
	item.SubscriptionType = localfood.SubscriptionType(subscriptionType)
	item.TargetType = localfood.ProfileTargetType(targetType)
	return item, true
}

func mustJSON(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "[]"
	}
	return string(encoded)
}

func decodeStringSlice(value []byte) []string {
	var items []string
	if err := json.Unmarshal(value, &items); err != nil {
		return []string{}
	}
	return items
}

func decodeInt64Slice(value []byte) []int64 {
	var items []int64
	if err := json.Unmarshal(value, &items); err == nil {
		return items
	}
	var ints []int
	if err := json.Unmarshal(value, &ints); err != nil {
		return []int64{}
	}
	result := make([]int64, 0, len(ints))
	for _, item := range ints {
		result = append(result, int64(item))
	}
	return result
}

func decodeIntSlice(value []byte) []int {
	var items []int
	if err := json.Unmarshal(value, &items); err == nil {
		return items
	}
	var int64s []int64
	if err := json.Unmarshal(value, &int64s); err != nil {
		return []int{}
	}
	result := make([]int, 0, len(int64s))
	for _, item := range int64s {
		result = append(result, int(item))
	}
	return result
}

func itoa(value int) string {
	return strconv.Itoa(value)
}

func nullableInt64(value int64) any {
	if value <= 0 {
		return nil
	}
	return value
}
