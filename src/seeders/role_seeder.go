package seeders

import (
	"log"

	"HomeTestBackendDev_Sagara/src/models"

	"gorm.io/gorm"
)

// SeedRoles creates initial roles in the database
func SeedRoles(db *gorm.DB) error {
	roles := []models.Role{
		{Name: models.RoleUser},
		{Name: models.RoleAdmin},
	}

	for _, role := range roles {
		var existingRole models.Role
		err := db.Where("name = ?", role.Name).First(&existingRole).Error

		if err == gorm.ErrRecordNotFound {
			if err := db.Create(&role).Error; err != nil {
				return err
			}
			log.Printf("Role '%s' created successfully", role.Name)
		} else if err != nil {
			return err
		} else {
			log.Printf("Role '%s' already exists", role.Name)
		}
	}

	return nil
}
