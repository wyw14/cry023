db = db.getSiblingDB("cry023");
db.users.createIndex({"value.email": 1}, {unique: true});
db.projects.createIndex({"value.name": 1}, {unique: true});
db.memberships.createIndex({"value.projectid": 1, "value.userid": 1}, {unique: true});
db.timesheets.createIndex({"value.projectid": 1, "value.status": 1});
db.timesheets.createIndex({"value.creatorid": 1, "value.createdat": -1});
db.refresh_tokens.createIndex({"value.familyid": 1});
