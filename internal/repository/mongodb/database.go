package mongodb

import (
	"context"
	"net/url"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type Database struct {
	Client *mongo.Client
	DB     *mongo.Database
}

func Open(ctx context.Context, uri string) (*Database, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, err
	}
	name := "cry023"
	if parsed, err := url.Parse(uri); err == nil && strings.Trim(parsed.Path, "/") != "" {
		name = strings.Trim(parsed.Path, "/")
	}
	return &Database{Client: client, DB: client.Database(name)}, nil
}

func (d *Database) Migrate(ctx context.Context) error {
	indexes := map[string][]mongo.IndexModel{
		"users":       {{Keys: bson.D{{Key: "value.email", Value: 1}}, Options: options.Index().SetUnique(true)}},
		"projects":    {{Keys: bson.D{{Key: "value.name", Value: 1}}, Options: options.Index().SetUnique(true)}},
		"memberships": {{Keys: bson.D{{Key: "value.projectid", Value: 1}, {Key: "value.userid", Value: 1}}, Options: options.Index().SetUnique(true)}},
		"timesheets": {
			{Keys: bson.D{{Key: "value.projectid", Value: 1}, {Key: "value.status", Value: 1}}},
			{Keys: bson.D{{Key: "value.creatorid", Value: 1}, {Key: "value.createdat", Value: -1}}},
		},
		"invitations":    {{Keys: bson.D{{Key: "value.projectid", Value: 1}, {Key: "value.status", Value: 1}}}},
		"comments":       {{Keys: bson.D{{Key: "value.timesheetid", Value: 1}, {Key: "value.createdat", Value: 1}}}},
		"activities":     {{Keys: bson.D{{Key: "value.projectid", Value: 1}, {Key: "value.createdat", Value: -1}}}},
		"refresh_tokens": {{Keys: bson.D{{Key: "value.familyid", Value: 1}}}},
	}
	for collection, models := range indexes {
		if _, err := d.DB.Collection(collection).Indexes().CreateMany(ctx, models); err != nil {
			return err
		}
	}
	return nil
}

func (d *Database) Ready(ctx context.Context) error {
	return d.Client.Ping(ctx, readpref.Primary())
}
