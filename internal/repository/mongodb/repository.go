package mongodb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/wyw14/cry023/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Repository struct{ db *mongo.Database }

func NewRepository(db *mongo.Database) *Repository { return &Repository{db: db} }

type document[T any] struct {
	ID    string `bson:"_id"`
	Value T      `bson:"value"`
}

type idempotencyRecord struct {
	ID        string    `bson:"_id"`
	State     string    `bson:"state"`
	Value     string    `bson:"value"`
	UpdatedAt time.Time `bson:"updated_at"`
}

func operationContext(ctx context.Context) context.Context {
	return context.Background()
}

func mapError(err error) error {
	if errors.Is(err, mongo.ErrNoDocuments) {
		return domain.ErrNotFound
	}
	if mongo.IsDuplicateKeyError(err) {
		return domain.ErrConflict
	}
	return err
}

func insertOne[T any](ctx context.Context, collection *mongo.Collection, id string, value T) error {
	_, err := collection.InsertOne(operationContext(ctx), document[T]{ID: id, Value: value})
	return mapError(err)
}

func replaceOne[T any](ctx context.Context, collection *mongo.Collection, id string, value T) error {
	result, err := collection.ReplaceOne(operationContext(ctx), bson.M{"_id": id}, document[T]{ID: id, Value: value})
	if err != nil {
		return mapError(err)
	}
	if result.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func findOne[T any](ctx context.Context, collection *mongo.Collection, filter any) (T, error) {
	var result document[T]
	err := collection.FindOne(operationContext(ctx), filter).Decode(&result)
	return result.Value, mapError(err)
}

func findMany[T any](ctx context.Context, collection *mongo.Collection, filter any) ([]T, error) {
	cursor, err := collection.Find(operationContext(ctx), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var docs []document[T]
	if err := cursor.All(operationContext(ctx), &docs); err != nil {
		return nil, err
	}
	result := make([]T, 0, len(docs))
	for _, item := range docs {
		result = append(result, item.Value)
	}
	return result, nil
}

func (r *Repository) CreateUser(ctx context.Context, value domain.User) error {
	return insertOne(ctx, r.db.Collection("users"), value.ID, value)
}
func (r *Repository) UpdateUser(ctx context.Context, value domain.User) error {
	return replaceOne(ctx, r.db.Collection("users"), value.ID, value)
}
func (r *Repository) UserByID(ctx context.Context, id string) (domain.User, error) {
	return findOne[domain.User](ctx, r.db.Collection("users"), bson.M{"_id": id})
}
func (r *Repository) UserByEmail(ctx context.Context, email string) (domain.User, error) {
	return findOne[domain.User](ctx, r.db.Collection("users"), bson.M{"value.email": email})
}
func (r *Repository) ListUsers(ctx context.Context) ([]domain.User, error) {
	return findMany[domain.User](ctx, r.db.Collection("users"), bson.M{})
}

func (r *Repository) CreateProject(ctx context.Context, value domain.Project) error {
	return insertOne(ctx, r.db.Collection("projects"), value.ID, value)
}
func (r *Repository) UpdateProject(ctx context.Context, value domain.Project) error {
	return replaceOne(ctx, r.db.Collection("projects"), value.ID, value)
}
func (r *Repository) ProjectByID(ctx context.Context, id string) (domain.Project, error) {
	return findOne[domain.Project](ctx, r.db.Collection("projects"), bson.M{"_id": id})
}
func (r *Repository) ListProjects(ctx context.Context) ([]domain.Project, error) {
	return findMany[domain.Project](ctx, r.db.Collection("projects"), bson.M{})
}

func membershipID(projectID, userID string) string { return projectID + ":" + userID }

func (r *Repository) UpsertMembership(ctx context.Context, value domain.Membership) error {
	id := membershipID(value.ProjectID, value.UserID)
	_, err := r.db.Collection("memberships").ReplaceOne(
		operationContext(ctx), bson.M{"_id": id}, document[domain.Membership]{ID: id, Value: value},
		options.Replace().SetUpsert(true),
	)
	return mapError(err)
}
func (r *Repository) Membership(ctx context.Context, projectID, userID string) (domain.Membership, error) {
	return findOne[domain.Membership](ctx, r.db.Collection("memberships"), bson.M{"_id": membershipID(projectID, userID)})
}
func (r *Repository) ListMemberships(ctx context.Context, projectID string) ([]domain.Membership, error) {
	return findMany[domain.Membership](ctx, r.db.Collection("memberships"), bson.M{"value.projectid": projectID})
}

func (r *Repository) TransferOwnership(ctx context.Context, projectID, ownerID, targetID string) error {
	session, err := r.db.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)
	_, err = session.WithTransaction(operationContext(ctx), func(sc mongo.SessionContext) (any, error) {
		project, err := r.ProjectByID(sc, projectID)
		if err != nil {
			return nil, err
		}
		owner, err := r.Membership(sc, projectID, ownerID)
		if err != nil {
			return nil, err
		}
		target, err := r.Membership(sc, projectID, targetID)
		if err != nil {
			return nil, err
		}
		project.OwnerID = targetID
		owner.Role = domain.RoleMember
		target.Role = domain.RoleOwner
		if err := r.UpdateProject(sc, project); err != nil {
			return nil, err
		}
		if err := r.UpsertMembership(sc, owner); err != nil {
			return nil, err
		}
		if err := r.UpsertMembership(sc, target); err != nil {
			return nil, err
		}
		return nil, nil
	})
	return err
}

func (r *Repository) CreateInvitation(ctx context.Context, value domain.Invitation) error {
	return insertOne(ctx, r.db.Collection("invitations"), value.ID, value)
}
func (r *Repository) InvitationByID(ctx context.Context, id string) (domain.Invitation, error) {
	return findOne[domain.Invitation](ctx, r.db.Collection("invitations"), bson.M{"_id": id})
}
func (r *Repository) UpdateInvitation(ctx context.Context, value domain.Invitation) error {
	return replaceOne(ctx, r.db.Collection("invitations"), value.ID, value)
}
func (r *Repository) ListInvitations(ctx context.Context, projectID string) ([]domain.Invitation, error) {
	return findMany[domain.Invitation](ctx, r.db.Collection("invitations"), bson.M{"value.projectid": projectID})
}

func (r *Repository) CreateTimesheet(ctx context.Context, value domain.Timesheet) error {
	return insertOne(ctx, r.db.Collection("timesheets"), value.ID, value)
}
func (r *Repository) UpdateTimesheet(ctx context.Context, value domain.Timesheet) error {
	return replaceOne(ctx, r.db.Collection("timesheets"), value.ID, value)
}
func (r *Repository) TimesheetByID(ctx context.Context, id string) (domain.Timesheet, error) {
	return findOne[domain.Timesheet](ctx, r.db.Collection("timesheets"), bson.M{"_id": id})
}
func (r *Repository) ListTimesheets(ctx context.Context, projectID string) ([]domain.Timesheet, error) {
	return findMany[domain.Timesheet](ctx, r.db.Collection("timesheets"), bson.M{"value.projectid": projectID})
}
func (r *Repository) CreateComment(ctx context.Context, value domain.Comment) error {
	return insertOne(ctx, r.db.Collection("comments"), value.ID, value)
}
func (r *Repository) ListComments(ctx context.Context, timesheetID string) ([]domain.Comment, error) {
	return findMany[domain.Comment](ctx, r.db.Collection("comments"), bson.M{"value.timesheetid": timesheetID})
}

func (r *Repository) AppendActivity(ctx context.Context, value domain.Activity) error {
	return insertOne(ctx, r.db.Collection("activities"), value.ID, value)
}
func (r *Repository) ListActivities(ctx context.Context, projectID string) ([]domain.Activity, error) {
	return findMany[domain.Activity](ctx, r.db.Collection("activities"), bson.M{"value.projectid": projectID})
}
func (r *Repository) AppendAudit(ctx context.Context, value domain.AuditEvent) error {
	return insertOne(ctx, r.db.Collection("audit_events"), value.ID, value)
}
func (r *Repository) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	return findMany[domain.AuditEvent](ctx, r.db.Collection("audit_events"), bson.M{})
}

func (r *Repository) StoreRefreshToken(ctx context.Context, value domain.RefreshToken) error {
	return insertOne(ctx, r.db.Collection("refresh_tokens"), value.Hash, value)
}
func (r *Repository) RefreshToken(ctx context.Context, hash string) (domain.RefreshToken, error) {
	return findOne[domain.RefreshToken](ctx, r.db.Collection("refresh_tokens"), bson.M{"_id": hash})
}
func (r *Repository) UpdateRefreshToken(ctx context.Context, value domain.RefreshToken) error {
	return replaceOne(ctx, r.db.Collection("refresh_tokens"), value.Hash, value)
}
func (r *Repository) ConsumeRefreshToken(ctx context.Context, hash string, now time.Time) (domain.RefreshToken, error) {
	var result document[domain.RefreshToken]
	err := r.db.Collection("refresh_tokens").FindOneAndUpdate(
		operationContext(ctx),
		bson.M{"_id": hash, "value.usedat": nil, "value.revokedat": nil, "value.expiresat": bson.M{"$gt": now}},
		bson.M{"$set": bson.M{"value.usedat": now}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&result)
	if err == nil {
		return result.Value, nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return domain.RefreshToken{}, err
	}
	stored, lookupErr := r.RefreshToken(ctx, hash)
	if lookupErr != nil {
		return domain.RefreshToken{}, lookupErr
	}
	if rotateErr := stored.CanRotate(now); rotateErr != nil {
		return domain.RefreshToken{}, rotateErr
	}
	return domain.RefreshToken{}, domain.ErrConflict
}
func (r *Repository) RevokeTokenFamily(ctx context.Context, familyID string, now time.Time) error {
	_, err := r.db.Collection("refresh_tokens").UpdateMany(
		operationContext(ctx), bson.M{"value.familyid": familyID}, bson.M{"$set": bson.M{"value.revokedat": now}},
	)
	return err
}

func (r *Repository) DoIdempotent(ctx context.Context, scope string, fn func() (string, error)) (string, error) {
	collection := r.db.Collection("idempotency_keys")
	now := time.Now().UTC()
	_, err := collection.InsertOne(operationContext(ctx), idempotencyRecord{ID: scope, State: "pending", UpdatedAt: now})
	if mongo.IsDuplicateKeyError(err) {
		ticker := time.NewTicker(5 * time.Millisecond)
		defer ticker.Stop()
		for {
			var existing idempotencyRecord
			if findErr := collection.FindOne(operationContext(ctx), bson.M{"_id": scope}).Decode(&existing); findErr != nil {
				return "", mapError(findErr)
			}
			if existing.State == "complete" {
				return existing.Value, nil
			}
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-ticker.C:
			}
		}
	}
	if err != nil {
		return "", err
	}
	value, callErr := fn()
	if callErr != nil {
		_, _ = collection.DeleteOne(operationContext(ctx), bson.M{"_id": scope})
		return "", callErr
	}
	_, err = collection.UpdateOne(operationContext(ctx), bson.M{"_id": scope, "state": "pending"}, bson.M{"$set": bson.M{"state": "complete", "value": value, "updated_at": time.Now().UTC()}})
	return value, err
}

var _ = fmt.Sprintf
