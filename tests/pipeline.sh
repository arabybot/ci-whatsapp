#!/usr/bin/env bash
# Runs the finished image as a step of a real Woodpecker pipeline, against a stand-in for ArabyBot's API.
set -euo pipefail
cd "$(dirname "$0")/.."
work=$(mktemp -d)

openssl req -x509 -newkey rsa:2048 -nodes -days 2 -subj /CN=app.arabybot.com -addext subjectAltName=DNS:app.arabybot.com -keyout "$work/key.pem" -out "$work/cert.pem" 2> /dev/null
CGO_ENABLED=0 go build -o "$work/serve" ./tests/serve
docker network create ci-whatsapp
docker run -d --name arabybot --network ci-whatsapp --network-alias app.arabybot.com -v "$work:/work" alpine:3 /work/serve /work/cert.pem /work/key.pem

# the image, with the stand-in's certificate as the one it trusts
docker build -q -t ci-whatsapp:local .
printf 'FROM ci-whatsapp:local\nCOPY cert.pem /etc/ssl/certs/ca-certificates.crt\n' | docker build -q -t ci-whatsapp:test -f - "$work"

woodpecker-cli exec --network ci-whatsapp --repo octocat/shop --commit-branch main --commit-message 'Fix the cart' --commit-author-name sara tests/pipeline.yml
docker logs arabybot 2>&1 | tee "$work/log"
test "$(grep -c '"template":"server_alert"' "$work/log")" = 2
grep -q '"to":"201001234567"' "$work/log"
grep -q 'octocat/shop main' "$work/log"
grep -q 'Fix the cart' "$work/log"

# the way GitLab CI runs it: a shell in the image, and settings from the environment
docker run --rm --network ci-whatsapp --entrypoint '' -e GITLAB_CI=true -e CI_PROJECT_PATH=octocat/cafe -e CI_COMMIT_REF_NAME=main \
  -e CI_COMMIT_MESSAGE="$(printf 'New menu\n\nmore')" -e CI_COMMIT_AUTHOR='Sara <sara@example.com>' -e CI_PIPELINE_URL=https://gitlab.example.com/1 \
  -e ARABYBOT_KEY=abk_test -e ARABYBOT_TO='201001234567, 966501234567' -e ARABYBOT_TEMPLATE=server_alert -e ARABYBOT_STATUS=failure ci-whatsapp:test sh -c ci-whatsapp
docker logs arabybot 2>&1 | grep -F '"variables":["[FAILED] octocat/cafe main","New menu (Sara) https://gitlab.example.com/1"]'

# a refusal must stop the step
if docker run --rm --network ci-whatsapp -e ARABYBOT_KEY=abk_wrong -e ARABYBOT_TO=201001234567 -e ARABYBOT_TEMPLATE=server_alert ci-whatsapp:test; then
  echo 'a wrong key was taken' && exit 1
fi
echo 'every pipeline told the team'
