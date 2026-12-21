package store

import (
	"strings"
	"testing"
)

func TestSecretsEncryptedAtRest(t *testing.T) {
	in := setupInstall(t)
	token := "xoxb-test-not-a-real-token"
	linear := "lin_api_test_not_a_real_key"
	org, err := in.store.GetOrg(in.ctx, in.user.OrganisationID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.UpdateOrg(in.ctx, org.ID, org.Name, org.DefaultProjectID, &linear, nil, nil, &token, org.SlackChannelID, false, false, false, false, false, nil); err != nil {
		t.Fatal(err)
	}

	var slackBlob, linearBlob, ingestBlob string
	if err := in.store.pool.QueryRow(in.ctx, `SELECT slack_bot_token, linear_api_key FROM organisations WHERE id = $1`, org.ID).Scan(&slackBlob, &linearBlob); err != nil {
		t.Fatal(err)
	}
	if err := in.store.pool.QueryRow(in.ctx, `SELECT secret_key FROM ingest_keys WHERE organisation_id = $1 AND archived_at IS NULL LIMIT 1`, org.ID).Scan(&ingestBlob); err != nil {
		t.Fatal(err)
	}
	for name, blob := range map[string]string{"slack": slackBlob, "linear": linearBlob, "ingest": ingestBlob} {
		if !strings.HasPrefix(blob, "v1:") {
			t.Fatalf("%s blob %q: want v1 prefix", name, blob)
		}
		if strings.Contains(blob, token) || strings.Contains(blob, linear) || strings.Contains(blob, in.sec) {
			t.Fatalf("%s blob leaked plaintext", name)
		}
	}

	got, err := in.store.GetOrg(in.ctx, org.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.SlackBotToken == nil || *got.SlackBotToken != token {
		t.Fatalf("slack token %+v", got.SlackBotToken)
	}
	if got.LinearAPIKey == nil || *got.LinearAPIKey != linear {
		t.Fatalf("linear key %+v", got.LinearAPIKey)
	}
	keys, err := in.store.ListIngestKeys(in.ctx, org.ID, "http://127.0.0.1:8080", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 || !strings.Contains(keys[0].DSN, in.sec) {
		t.Fatalf("dsn %+v", keys)
	}
}
