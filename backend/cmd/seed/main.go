package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"dianzhu/backend/internal/place/repository"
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

	places := repository.DefaultSeedPlaces()
	for _, place := range places {
		if _, err := pool.Exec(ctx, `
			INSERT INTO places (
			  id, slug, name, city_code, category, latitude, longitude,
			  district, address_text, status, current_lord_name, current_guide_text,
			  distance_km, verified, image_url, list_note
			) VALUES (
			  $1, $2, $3, $4, $5, $6, $7,
			  $8, $9, $10, $11, $12,
			  $13, $14, $15, $16
			)
			ON CONFLICT (id) DO UPDATE SET
			  slug = EXCLUDED.slug,
			  name = EXCLUDED.name,
			  city_code = EXCLUDED.city_code,
			  category = EXCLUDED.category,
			  latitude = EXCLUDED.latitude,
			  longitude = EXCLUDED.longitude,
			  district = EXCLUDED.district,
			  address_text = EXCLUDED.address_text,
			  status = EXCLUDED.status,
			  current_lord_name = EXCLUDED.current_lord_name,
			  current_guide_text = EXCLUDED.current_guide_text,
			  distance_km = EXCLUDED.distance_km,
			  verified = EXCLUDED.verified,
			  image_url = EXCLUDED.image_url,
			  list_note = EXCLUDED.list_note
		`,
			place.ID,
			place.Slug,
			place.Name,
			place.CityCode,
			place.Category,
			place.Latitude,
			place.Longitude,
			place.District,
			place.AddressText,
			place.Status,
			place.CurrentLordName,
			place.CurrentGuideText,
			place.DistanceKilometers,
			place.Verified,
			place.ImageURL,
			place.ListNote,
		); err != nil {
			fmt.Fprintf(os.Stderr, "seed place %s failed: %v\n", place.Slug, err)
			os.Exit(1)
		}

		if _, err := pool.Exec(ctx, `
			INSERT INTO place_images (id, place_id, url, sort_order, status)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (id) DO UPDATE SET
			  place_id = EXCLUDED.place_id,
			  url = EXCLUDED.url,
			  sort_order = EXCLUDED.sort_order,
			  status = EXCLUDED.status
		`,
			place.ID+9000,
			place.ID,
			place.ImageURL,
			0,
			"ACTIVE",
		); err != nil {
			fmt.Fprintf(os.Stderr, "seed place image %s failed: %v\n", place.Slug, err)
			os.Exit(1)
		}
	}

	fmt.Printf("seeded %d places\n", len(places))
}
