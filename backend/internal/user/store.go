package user

import (
	"strconv"
	"sync"
)

const DefaultUserID int64 = 101

type User struct {
	ID                int64
	Nickname          string
	AvatarURL         string
	Bio               string
	PreferredLanguage string
	CityCode          string
}

type ProfileSummary struct {
	UserID          int64   `json:"user_id"`
	Nickname        string  `json:"nickname"`
	AvatarURL       string  `json:"avatar_url,omitempty"`
	Bio             string  `json:"bio,omitempty"`
	PreferredLang   string  `json:"preferred_language"`
	CityCode        string  `json:"city_code"`
	ArrivalCount    int     `json:"arrival_count"`
	LordCount       int     `json:"lord_count"`
	TagCount        int     `json:"tag_count"`
	SavedCount      int     `json:"saved_count"`
	SavedPlaceCount int     `json:"saved_place_count"`
	UserWeight      float64 `json:"user_weight"`
}

type Store struct {
	mu    sync.RWMutex
	users map[int64]*User
}

func NewStore() *Store {
	s := &Store{users: map[int64]*User{}}
	s.seed()
	return s
}

func (s *Store) seed() {
	s.users[DefaultUserID] = &User{
		ID:                DefaultUserID,
		Nickname:          "今天在场",
		AvatarURL:         "https://images.unsplash.com/photo-1500648767791-00dcc994a43e?auto=format&fit=crop&w=256&q=80",
		Bio:               "真实到场后再发言，偏爱下午与夜里更有节奏的地点。",
		PreferredLanguage: "zh-CN",
		CityCode:          "shanghai",
	}
}

func (s *Store) ProfileSummary(userID int64) ProfileSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.profileSummaryLocked(userID)
}

func (s *Store) UpdateUserPreferences(userID int64, preferredLanguage string) ProfileSummary {
	s.mu.Lock()
	defer s.mu.Unlock()

	user := s.ensureUserLocked(userID)
	normalized := trim(preferredLanguage)
	if normalized != "" {
		user.PreferredLanguage = normalized
	}
	return s.profileSummaryLocked(userID)
}

func (s *Store) profileSummaryLocked(userID int64) ProfileSummary {
	user := s.ensureUserLocked(userID)
	return ProfileSummary{
		UserID:          user.ID,
		Nickname:        user.Nickname,
		AvatarURL:       user.AvatarURL,
		Bio:             user.Bio,
		PreferredLang:   user.PreferredLanguage,
		CityCode:        user.CityCode,
		ArrivalCount:    0,
		LordCount:       0,
		TagCount:        0,
		SavedCount:      0,
		SavedPlaceCount: 0,
		UserWeight:      1.0,
	}
}

func (s *Store) ensureUserLocked(userID int64) *User {
	user, ok := s.users[userID]
	if ok {
		return user
	}
	user = &User{
		ID:                userID,
		Nickname:          "用户" + strconv.FormatInt(userID, 10),
		Bio:               "新加入的城市探索者",
		PreferredLanguage: "zh-CN",
		CityCode:          "shanghai",
	}
	s.users[userID] = user
	return user
}

func trim(s string) string {
	if len(s) == 0 {
		return ""
	}
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	j := len(s)
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t' || s[j-1] == '\n' || s[j-1] == '\r') {
		j--
	}
	return s[i:j]
}
