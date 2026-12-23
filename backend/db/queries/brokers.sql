-- name: PutBrokerCredential :exec
INSERT INTO broker_credentials (name, ciphertext, updated_at)
VALUES ($1, $2, $3)
ON CONFLICT (name) DO UPDATE
SET ciphertext = EXCLUDED.ciphertext,
    updated_at = EXCLUDED.updated_at;

-- name: GetBrokerCredential :one
SELECT ciphertext
FROM broker_credentials
WHERE name = $1;

-- name: HasBrokerCredential :one
SELECT EXISTS(SELECT 1 FROM broker_credentials WHERE name = $1);

-- name: DeleteBrokerCredential :exec
DELETE FROM broker_credentials WHERE name = $1;
