package repositories

import (
	"context"
	"time"

	domain "fms/Domain"
	infrastructure "fms/Infrastructure"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type BudgetRepository interface {
	CreateBudget(b *domain.Budget) error
	GetBudgetByID(id primitive.ObjectID) (*domain.Budget, error)
	GetAllBudgets() ([]domain.Budget, error)
}

type budgetRepository struct {
	collection *mongo.Collection
}

func NewBudgetRepository(client *mongo.Client) BudgetRepository {
	collection := infrastructure.GetCollection(client, "budgets")
	return &budgetRepository{collection: collection}
}

func (r *budgetRepository) CreateBudget(b *domain.Budget) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := r.collection.InsertOne(ctx, b)
	return err
}

func (r *budgetRepository) GetBudgetByID(id primitive.ObjectID) (*domain.Budget, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var b domain.Budget
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&b)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *budgetRepository) GetAllBudgets() ([]domain.Budget, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []domain.Budget
	for cursor.Next(ctx) {
		var b domain.Budget
		if err := cursor.Decode(&b); err != nil {
			return nil, err
		}
		results = append(results, b)
	}
	return results, nil
}
