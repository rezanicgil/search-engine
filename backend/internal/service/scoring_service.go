// scoring_service.go - Content scoring business logic
// Implements the scoring algorithm for content ranking
package service

import (
	"context"
	"fmt"
	"log"
	"search-engine/backend/internal/repository"
	"search-engine/backend/internal/scoring"
)

// ScoringService handles scoring operations for content
// This service orchestrates scoring calculations and database updates
type ScoringService struct {
	contentRepo *repository.ContentRepository
}

// NewScoringService creates a new ScoringService instance
func NewScoringService(contentRepo *repository.ContentRepository) *ScoringService {
	return &ScoringService{
		contentRepo: contentRepo,
	}
}

// CalculateScoreForContent calculates and updates the score for a single content item
// This is used when content is created or updated
func (s *ScoringService) CalculateScoreForContent(contentID int64) error {
	// Use background context for scoring operations (not tied to HTTP request)
	ctx := context.Background()

	// Get content from database
	content, err := s.contentRepo.GetByID(ctx, contentID)
	if err != nil {
		return fmt.Errorf("failed to get content: %w", err)
	}

	// Calculate final score
	score := scoring.CalculateFinalScore(content)

	// Update score in database
	if err := s.contentRepo.UpdateScore(contentID, score); err != nil {
		return fmt.Errorf("failed to update score: %w", err)
	}

	log.Printf("Updated score for content %d: %.4f", contentID, score)
	return nil
}

// RecalculateScoresForProvider recalculates scores for all content from a specific provider
// This is useful after syncing data from a provider
func (s *ScoringService) RecalculateScoresForProvider(providerID int) error {
	log.Printf("Starting score recalculation for provider %d...", providerID)

	batchSize := 100
	offset := 0

	for {
		// Fetch a batch of content items for this provider
		contents, err := s.contentRepo.GetByProviderID(providerID, batchSize, offset)
		if err != nil {
			return fmt.Errorf("failed to get content batch: %w", err)
		}

		// If no more content, we're done
		if len(contents) == 0 {
			break
		}

		// Calculate and update scores for this batch
		updated := 0
		for _, content := range contents {
			score := scoring.CalculateFinalScore(content)
			if err := s.contentRepo.UpdateScore(content.ID, score); err != nil {
				log.Printf("Failed to update score for content %d: %v", content.ID, err)
				continue
			}
			updated++
		}

		log.Printf("Updated scores for %d content items from provider %d (offset: %d)", updated, providerID, offset)

		// Move to next batch
		offset += batchSize

		// If we got fewer items than batch size, we're done
		if len(contents) < batchSize {
			break
		}
	}

	log.Printf("Score recalculation completed for provider %d", providerID)
	return nil
}
