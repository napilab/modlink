#!/bin/bash

CI_PROJECT_NAME=modlink
CI_COMMIT_TAG=v0.1.1
CODENAME=$(eval $(cat /etc/os-release); echo -n $VERSION_CODENAME)
eval $(sed -nr '/^\s+ARCH/,/^$/s/:\s+/=/p' .gitlab-ci.yml|sed -r 's/^\s+/export /')

sed -nr '/mkdebian/,/dpkg/s/^\s+//p' .gitlab-ci.yml
