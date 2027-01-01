package repository

import (
	"github.com/FrenaldyH/real-estate-ecommerce/backend/internal/model"
	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
)

type KnowledgeRepository interface {
	// SimilaritySearch mencari chunk paling relevan berdasarkan cosine distance
	SimilaritySearch(embedding pgvector.Vector, limit int) ([]model.KnowledgeChunk, error)
	// ReplaceSource swaps all chunks of one source atomically
	ReplaceSource(source model.ChunkSource, chunks []model.KnowledgeChunk) error
	// ReplaceProperty swaps the chunk of one property atomically
	ReplaceProperty(chunk *model.KnowledgeChunk) error
	DeleteProperty(id uint) error
}

type knowledgeRepository struct {
	db *gorm.DB
}

func NewKnowledgeRepository(db *gorm.DB) KnowledgeRepository {
	return &knowledgeRepository{db: db}
}

func (r *knowledgeRepository) SimilaritySearch(embedding pgvector.Vector, limit int) ([]model.KnowledgeChunk, error) {
	var chunks []model.KnowledgeChunk
	// <=> = cosine distance (semakin kecil = semakin mirip)
	// Hidden or deleted properties are left out here too, so an outdated index cannot reveal them.
	err := r.db.Raw(`
		SELECT id, source, ref_id, title, content, created_at, updated_at
		FROM knowledge_chunks k
		WHERE k.source <> 'property' OR EXISTS (
			SELECT 1 FROM properties p JOIN agents a ON a.id = p.agent_id
			WHERE p.id = k.ref_id AND p.deleted_at IS NULL AND p.status <> 'inactive'
				AND a.deleted_at IS NULL AND a.status = 'approved'
		)
		ORDER BY embedding <=> ?
		LIMIT ?
	`, embedding, limit).Scan(&chunks).Error
	return chunks, err
}

func (r *knowledgeRepository) ReplaceSource(source model.ChunkSource, chunks []model.KnowledgeChunk) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("source = ?", source).Delete(&model.KnowledgeChunk{}).Error; err != nil {
			return err
		}
		if len(chunks) == 0 {
			return nil
		}
		return tx.CreateInBatches(chunks, 50).Error
	})
}

func (r *knowledgeRepository) ReplaceProperty(chunk *model.KnowledgeChunk) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := (&knowledgeRepository{db: tx}).DeleteProperty(*chunk.RefID); err != nil {
			return err
		}
		return tx.Create(chunk).Error
	})
}

func (r *knowledgeRepository) DeleteProperty(id uint) error {
	return r.db.Where("source = ? AND ref_id = ?", model.ChunkSourceProperty, id).Delete(&model.KnowledgeChunk{}).Error
}
