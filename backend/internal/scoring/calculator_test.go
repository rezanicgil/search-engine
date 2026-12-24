package scoring

import (
	"math"
	"testing"
	"time"

	"search-engine/backend/internal/model"
)

func daysAgo(days int) time.Time {
	return time.Now().Add(-time.Duration(days) * 24 * time.Hour)
}

func TestFinalScore(t *testing.T) {
	eight := 8
	for name, test := range map[string]struct {
		content model.Content
		want    float64
	}{
		// (10000/1000 + 500/100) * 1.5 + 5 + (500/10000) * 10
		"new video": {model.Content{Type: model.ContentTypeVideo, Views: 10000, Likes: 500, PublishedAt: daysAgo(2)}, 28},
		// (8 + 100/50) * 1.0 + 1 + (100/8) * 5
		"older article": {model.Content{Type: model.ContentTypeArticle, ReadingTime: &eight, Reactions: 100, PublishedAt: daysAgo(40)}, 73.5},
		// No views and no reading time must not divide by zero.
		"video without views":          {model.Content{Type: model.ContentTypeVideo, PublishedAt: daysAgo(200)}, 0},
		"article without reading time": {model.Content{Type: model.ContentTypeArticle, Reactions: 50, PublishedAt: daysAgo(200)}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			if got := CalculateFinalScore(&test.content); math.Abs(got-test.want) > 1e-9 {
				t.Errorf("score = %v, want %v", got, test.want)
			}
		})
	}
}

func TestFreshnessChangesAfterAWeekAMonthAndThreeMonths(t *testing.T) {
	for days, want := range map[int]float64{0: 5, 7: 5, 8: 3, 30: 3, 31: 1, 90: 1, 91: 0} {
		if got := CalculateFreshnessScore(daysAgo(days)); got != want {
			t.Errorf("%d days: %v, want %v", days, got, want)
		}
	}
}
