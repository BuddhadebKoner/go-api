package models

import (
	"sync"
	"testing"

	"gorm.io/gorm/schema"
)

func TestMigrationModelsHaveValidAssociations(t *testing.T) {
	cacheStore := &sync.Map{}
	migrationModels := []interface{}{
		&User{},
		&SalaryCycle{},
		&Account{},
		&Category{},
		&Transaction{},
		&BudgetAllocation{},
		&FinancialGoal{},
		&GoalContribution{},
		&UserSetting{},
		&CycleSummary{},
	}

	for _, model := range migrationModels {
		if _, err := schema.Parse(model, cacheStore, schema.NamingStrategy{}); err != nil {
			t.Errorf("schema.Parse(%T): %v", model, err)
		}
	}
}
