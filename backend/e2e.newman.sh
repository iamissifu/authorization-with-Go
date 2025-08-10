#!/bin/sh
# Run end-to-end tests with Newman
newman run TaskManager.postman_collection.json -e e2e.postman_environment.json --bail --reporters cli,junit --reporter-junit-export e2e-report.xml
RESULT=$?
if [ $RESULT -ne 0 ]; then
  echo "E2E tests failed. See e2e-report.xml for details."
  exit 1
else
  echo "E2E tests passed."
fi 