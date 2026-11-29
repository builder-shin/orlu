#!/bin/bash
set -e -u -o pipefail
cd "$(dirname "$0")"
. .e2erc
[ -f .env.cloud ] && . .env.cloud

if [ "$SERVER" != "cloud" ]; then
  mme2e_log "Skipping cloud instance initialization: operation supported only for cloud server, but running with SERVER='$SERVER'"
  exit 0
elif [ -n "${ORLU_CUSTOMER_ID:-}" ]; then
  mme2e_log "Skipping cloud user creation: customer with ID '$ORLU_CUSTOMER_ID' is already configured. Please run 'make cloud-teardown' before creating a new user."
  exit 0
fi

mme2e_log "Initializing cloud tests"

# Assert that required variables are set
MME2E_ENVCHECK_MSG="variable required for initializing cloud tests, but is empty or unset."
: "${CWS_URL:?$MME2E_ENVCHECK_MSG}"
: "${ORLU_LICENSE:?$MME2E_ENVCHECK_MSG}"

response=$(curl -fsSL -X POST -H @- "${CWS_URL}/api/v1/tests/create-customer?sku=cloud-enterprise&is_paid=true" <<<"${CWS_EXTRA_HTTP_HEADERS:-}")
ORLU_CUSTOMER_ID=$(echo "$response" | jq -r .customer_id)
ORLU_CLOUD_API_KEY=$(echo "$response" | jq -r .api_key)
ORLU_CLOUD_INSTALLATION_ID=$(echo "$response" | jq -r .installation_id)

export ORLU_CUSTOMER_ID=$ORLU_CUSTOMER_ID
export ORLU_CLOUD_API_KEY=$ORLU_CLOUD_API_KEY
export ORLU_CLOUD_INSTALLATION_ID=$ORLU_CLOUD_INSTALLATION_ID
export ORLU_CLOUDSETTINGS_CWSURL=$CWS_URL
export ORLU_CLOUDSETTINGS_CWSAPIURL=$CWS_URL

mme2e_generate_envfile_from_var_names >.env.cloud <<EOF
ORLU_CLOUDSETTINGS_CWSURL
ORLU_CLOUDSETTINGS_CWSAPIURL
ORLU_CLOUD_API_KEY
ORLU_CUSTOMER_ID
ORLU_CLOUD_INSTALLATION_ID
EOF

mme2e_log "Test cloud customer created, ORLU_CUSTOMER_ID: $ORLU_CUSTOMER_ID."
