package repositories

import (
	"context"
	domain "fms/Domain"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type BudgetRepository interface {
	CreateBudget(b *domain.Budget) error
	GetBudgetByID(id primitive.ObjectID) (*domain.Budget, error)
	GetAllBudgets() ([]domain.Budget, error)
	UpdateBudget(b *domain.Budget) error
	GetBudgetsByDepartment(dept string) ([]domain.Budget, error)
	UpdateStatus(id primitive.ObjectID, status domain.BudgetStatus, approvedBy primitive.ObjectID) error
}

type budgetRepository struct {
	collection *mongo.Collection
}

func NewBudgetRepository(db *mongo.Database) domain.BudgetRepository {
	return &budgetRepository{
		collection: db.Collection("budgets"),
	}
}

func (r *budgetRepository) CreateBudget(b *domain.Budget) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if b.ID.IsZero() {
		b.ID = primitive.NewObjectID()
	}
	b.CreatedAt = time.Now()
	b.UpdatedAt = time.Now()
	if b.Status == "" {
		b.Status = domain.BudgetPending
	}
	b.RemainingBalance = b.Amount
	b.SpentAmount = 0

	_, err := r.collection.InsertOne(ctx, b)
	return err
}

func (r *budgetRepository) GetBudgetByID(id primitive.ObjectID) (*domain.Budget, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var b domain.Budget
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&b)
	return &b, err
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

func (r *budgetRepository) UpdateBudget(b *domain.Budget) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	b.UpdatedAt = time.Now()
	filter := bson.M{"_id": b.ID}
	update := bson.M{"$set": b}

	_, err := r.collection.UpdateOne(ctx, filter, update)
	return err
}

func (r *budgetRepository) GetBudgetsByDepartment(dept string) ([]domain.Budget, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := r.collection.Find(ctx, bson.M{"department": dept})
	if err != nil {
		return nil, err
	}

	var results []domain.Budget
	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	return results, nil
}

func (r *budgetRepository) UpdateStatus(id primitive.ObjectID, status domain.BudgetStatus, approvedBy primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"status":      status,
			"approved_by": approvedBy,
			"updated_at":  time.Now(),
		},
	}
	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, update)
	return err
}
