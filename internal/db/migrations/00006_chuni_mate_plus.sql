-- CHUNITHM MATE PLUS: login challenge progress (userLoginChallengeList).
-- +goose Up
CREATE TABLE chuni_item_login_challenge (
	id SERIAL NOT NULL, 
	"user" INTEGER NOT NULL, 
	version INTEGER NOT NULL, 
	"challengeId" INTEGER NOT NULL, 
	status INTEGER, 
	"exLoopCount" INTEGER, 
	count INTEGER, 
	"lastUpdateDate" VARCHAR(25), 
	"isValid" BOOLEAN, 
	PRIMARY KEY (id), 
	CONSTRAINT chuni_item_login_challenge_uk UNIQUE ("user", version, "challengeId"), 
	FOREIGN KEY("user") REFERENCES aime_user (id) ON DELETE cascade ON UPDATE cascade
);

-- +goose Down
DROP TABLE IF EXISTS "chuni_item_login_challenge" CASCADE;
