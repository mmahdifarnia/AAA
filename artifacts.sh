#!bin/bash

DOWNSTREAM_PIPELINE_ID=$(curl --header "PRIVATE-TOKEN: $ACCESS_TOKEN" \
    "https://gitlab.testiny.ir/api/v4/projects/mirror-map%2Foperation%2Fops/pipelines?ref=$1&status=success" | jq '.[0].id');

JOB_ID=$(curl --header "PRIVATE-TOKEN: $ACCESS_TOKEN" \
    "https://gitlab.testiny.ir/api/v4/projects/mirror-map%2Foperation%2Fops/pipelines/$DOWNSTREAM_PIPELINE_ID/jobs" | jq '.[] | select(.name == "'$2'") | .id');

wget --header="PRIVATE-TOKEN: $ACCESS_TOKEN" \
     -O artifacts.zip \
     "https://gitlab.testiny.ir/api/v4/projects/mirror-map%2Foperation%2Fops/jobs/$JOB_ID/artifacts"

unzip artifacts.zip
