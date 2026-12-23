-- name: HasImportFingerprint :one
SELECT EXISTS(SELECT 1 FROM import_fingerprints WHERE fingerprint = $1);

-- name: PutImportFingerprint :exec
INSERT INTO import_fingerprints (fingerprint, transaction_id, created_at)
VALUES ($1, $2, $3)
ON CONFLICT (fingerprint) DO NOTHING;
