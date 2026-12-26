package main

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
)

type SortMode string

const (
	SortByTime   SortMode = "time"
	SortByName   SortMode = "name"
	SortByAmount SortMode = "amount"
)

type Config struct {
	UserID, APIToken, Output                                    string
	TotalSponsor, AvatarSize                                    int
	AvatarRadius                                                float32
	AvatarCurve                                                 string
	Margin, AvatarsPerRow                                       int
	FontFile                                                    string
	FontSizeScale, PaddingXScale, PaddingYScale                 int
	Sort                                                        SortMode
	AnimationDelay, ActiveSponsorOpacity, ExpiredSponsorOpacity float32
	UseActiveOpacityWhenNoActive                                bool
}

func LoadConfig(lookup func(string) (string, bool)) (Config, error) {
	env := func(key string) string {
		v, _ := lookup("AFDIAN_" + key)

		return v
	}
	userID, apiToken := env("USER_ID"), env("API_TOKEN")

	if userID == "" || apiToken == "" {
		return Config{}, errors.New("AFDIAN_USER_ID and AFDIAN_API_TOKEN must be set")
	}

	integer := func(key string, fallback, minimum int) int {
		if n, err := strconv.Atoi(env(key)); err == nil && n >= minimum {
			return n
		}

		return fallback
	}
	number := func(key string, fallback, maximum float32) float32 {
		if n, err := strconv.ParseFloat(env(key), 32); err == nil && n >= 0 && n <= float64(maximum) {
			return float32(n)
		}

		return fallback
	}

	curve := strings.ToLower(env("AVATAR_CURVE"))
	if !slices.Contains([]string{"g2", "g3", "g4"}, curve) {
		curve = "circle"
	}

	mode := SortMode(strings.ToLower(env("SORT")))
	if mode != SortByName && mode != SortByAmount {
		mode = SortByTime
	}

	useActive, _ := strconv.ParseBool(env("USE_ACTIVE_OPACITY_WHEN_NO_ACTIVE"))

	return Config{
		UserID:                       userID,
		APIToken:                     apiToken,
		Output:                       cmp.Or(env("OUTPUT"), "./afdian-sponsor.svg"),
		TotalSponsor:                 integer("TOTAL_SPONSORS", 100, 1),
		AvatarSize:                   integer("AVATAR_SIZE", 300, 1),
		AvatarRadius:                 number("AVATAR_RADIUS", 50, 50),
		AvatarCurve:                  curve,
		Margin:                       integer("MARGIN", 50, 0),
		AvatarsPerRow:                integer("AVATARS_PER_ROW", 15, 1),
		FontFile:                     env("FONT_FILE"),
		FontSizeScale:                integer("FONTSIZE_SCALE", 8, 1),
		PaddingXScale:                integer("PADDINGX_SCALE", 2, 0),
		PaddingYScale:                integer("PADDINGY_SCALE", 4, 0),
		Sort:                         mode,
		AnimationDelay:               number("ANIMATION_DELAY", 0.15, math.MaxFloat32),
		ActiveSponsorOpacity:         number("ACTIVE_SPONSOR_OPACITY", 1, 1),
		ExpiredSponsorOpacity:        number("EXPIRED_SPONSOR_OPACITY", 0.5, 1),
		UseActiveOpacityWhenNoActive: useActive,
	}, nil
}
