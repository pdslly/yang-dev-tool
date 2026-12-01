package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

// Service manages local SQLite persistence for DevBox.
type Service struct {
	db     *gorm.DB
	dbPath string
}

// NewService initializes the SQLite database in the user config directory.
func NewService() (*Service, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = "."
	}
	appDir := filepath.Join(configDir, "DevBox")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return nil, fmt.Errorf("create app data dir: %w", err)
	}

	dbPath := filepath.Join(appDir, "devbox.db")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("open sqlite db: %w", err)
	}

	if err := db.AutoMigrate(&Favorite{}, &RecentTool{}, &Setting{}, &ToolHistory{}); err != nil {
		return nil, fmt.Errorf("migrate sqlite db: %w", err)
	}

	return &Service{db: db, dbPath: dbPath}, nil
}

// DBPath returns the path to the local SQLite database file.
func (s *Service) DBPath() string {
	return s.dbPath
}

// GetFavorites returns all favorited tool IDs ordered by newest first.
func (s *Service) GetFavorites() ([]string, error) {
	var favs []Favorite
	if err := s.db.Order("created_at desc").Find(&favs).Error; err != nil {
		return nil, err
	}
	ids := make([]string, len(favs))
	for i, f := range favs {
		ids[i] = f.ToolID
	}
	return ids, nil
}

// ToggleFavorite toggles a tool's favorite state and returns the new state.
func (s *Service) ToggleFavorite(toolID string) (bool, error) {
	var existing Favorite
	err := s.db.Where("tool_id = ?", toolID).First(&existing).Error
	if err == nil {
		if err := s.db.Delete(&existing).Error; err != nil {
			return false, err
		}
		return false, nil
	}
	if err != gorm.ErrRecordNotFound {
		return false, err
	}
	fav := Favorite{ToolID: toolID, CreatedAt: time.Now()}
	if err := s.db.Create(&fav).Error; err != nil {
		return false, err
	}
	return true, nil
}

// GetRecentTools returns recently used tool IDs ordered by most recent first.
func (s *Service) GetRecentTools(limit int) ([]string, error) {
	if limit <= 0 {
		limit = 20
	}
	var recents []RecentTool
	if err := s.db.Order("used_at desc").Limit(limit).Find(&recents).Error; err != nil {
		return nil, err
	}
	ids := make([]string, len(recents))
	for i, r := range recents {
		ids[i] = r.ToolID
	}
	return ids, nil
}

// RecordRecentTool records or updates the last-used timestamp for a tool.
func (s *Service) RecordRecentTool(toolID string) error {
	now := time.Now()
	return s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tool_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{"used_at": now}),
	}).Create(&RecentTool{
		ToolID: toolID,
		UsedAt: now,
	}).Error
}

// ClearRecentTools removes all recently used tool records.
func (s *Service) ClearRecentTools() error {
	return s.db.Where("1 = 1").Delete(&RecentTool{}).Error
}

// GetSettings returns all persisted settings as a key-value map.
func (s *Service) GetSettings() (map[string]string, error) {
	var rows []Setting
	if err := s.db.Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make(map[string]string, len(rows))
	for _, r := range rows {
		res[r.Key] = r.Value
	}
	return res, nil
}

// SetSetting persists a single setting key-value pair.
func (s *Service) SetSetting(key, value string) error {
	return s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.Assignments(map[string]interface{}{"value": value, "updated_at": time.Now()}),
	}).Create(&Setting{
		Key:       key,
		Value:     value,
		UpdatedAt: time.Now(),
	}).Error
}

// AddHistory appends a tool history entry if history is enabled.
func (s *Service) AddHistory(toolID, content string) error {
	if content == "" {
		return nil
	}
	return s.db.Create(&ToolHistory{
		ToolID:    toolID,
		Content:   content,
		CreatedAt: time.Now(),
	}).Error
}

// GetHistory returns recent history entries for a specific tool (or all if toolID is empty).
func (s *Service) GetHistory(toolID string, limit int) ([]ToolHistory, error) {
	if limit <= 0 {
		limit = 30
	}
	q := s.db.Order("created_at desc").Limit(limit)
	if toolID != "" {
		q = q.Where("tool_id = ?", toolID)
	}
	var rows []ToolHistory
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// ClearHistory deletes history for a tool, or all history if toolID is empty.
func (s *Service) ClearHistory(toolID string) error {
	q := s.db
	if toolID != "" {
		return q.Where("tool_id = ?", toolID).Delete(&ToolHistory{}).Error
	}
	return q.Where("1 = 1").Delete(&ToolHistory{}).Error
}
