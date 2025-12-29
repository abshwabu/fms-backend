package repositories

import (
	"context"
	Domain "fms/Domain"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type expenseRepository struct {
	collection *mongo.Collection
}

func NewExpenseRepository(db *mongo.Database) Domain.ExpenseRepository {
	return &expenseRepository{
		collection: db.Collection("expenses"),
	}
}

func (r *expenseRepository) Create(expense *Domain.Expense) error {
	expense.ID = primitive.NewObjectID()
	expense.CreatedAt = time.Now()
	expense.UpdatedAt = time.Now()
	expense.Status = "pending"

	_, err := r.collection.InsertOne(context.TODO(), expense)
	return err
}

func (r *expenseRepository) FindAll(filter interface{}) ([]*Domain.Expense, error) {
	cursor, err := r.collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, err
	}
	var expenses []*Domain.Expense
	if err = cursor.All(context.TODO(), &expenses); err != nil {
		return nil, err
	}
	return expenses, nil
}

func (r *expenseRepository) FindByID(id primitive.ObjectID) (*Domain.Expense, error) {
	var expense Domain.Expense
	err := r.collection.FindOne(context.TODO(), bson.M{"_id": id}).Decode(&expense)
	return &expense, err
}

func (r *expenseRepository) Update(expense *Domain.Expense) error {
	expense.UpdatedAt = time.Now()
	_, err := r.collection.ReplaceOne(context.TODO(), bson.M{"_id": expense.ID}, expense)
	return err
}

func (r *expenseRepository) GetTotalSpendingByCategory() ([]bson.M, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"status": "verified"}}},
		{{Key: "$group", Value: bson.M{
			"_id":          "$category",
			"total_amount": bson.M{"$sum": "$amount"},
			"count":        bson.M{"$sum": 1},
		}}},
	}

	cursor, err := r.collection.Aggregate(context.TODO(), pipeline)
	if err != nil {
		return nil, err
	}

	var results []bson.M
	if err = cursor.All(context.TODO(), &results); err != nil {
		return nil, err
	}

	return results, nil
}
