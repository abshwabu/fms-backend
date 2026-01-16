package repositories

import (
	"context"
	domain "fms/Domain"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type CashRequestRepository interface {
	Create(req *domain.CashRequest) error
	FindByID(id primitive.ObjectID) (*domain.CashRequest, error)
	FindAll() ([]domain.CashRequest, error)
	UpdateStatus(id primitive.ObjectID, status domain.CashRequestStatus) error
	UpdateDisbursed(id primitive.ObjectID, disbursedBy primitive.ObjectID) error
}

type cashRequestRepository struct {
	collection *mongo.Collection
}

func NewCashRequestRepository(db *mongo.Database) domain.CashRequestRepository {
	return &cashRequestRepository{
		collection: db.Collection("cash_requests"),
	}
}

func (r *cashRequestRepository) Create(req *domain.CashRequest) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req.ID = primitive.NewObjectID()
	req.CreatedAt = time.Now()
	req.UpdatedAt = time.Now()
	req.Status = domain.CashPending

	_, err := r.collection.InsertOne(ctx, req)
	return err
}

func (r *cashRequestRepository) FindByID(id primitive.ObjectID) (*domain.CashRequest, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var req domain.CashRequest
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&req)
	return &req, err
}

func (r *cashRequestRepository) FindAll() ([]domain.CashRequest, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	var results []domain.CashRequest
	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	return results, nil
}

func (r *cashRequestRepository) UpdateStatus(id primitive.ObjectID, status domain.CashRequestStatus) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"status":     status,
			"updated_at": time.Now(),
		},
	}
	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, update)
	return err
}

func (r *cashRequestRepository) UpdateDisbursed(id primitive.ObjectID, disbursedBy primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"status":       domain.CashDisbursed,
			"disbursed_by": disbursedBy,
			"updated_at":   time.Now(),
		},
	}

	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, update)
	return err
}
