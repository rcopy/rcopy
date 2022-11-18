#!/bin/sh
token=$1
if [ -z "$token" ]
then
    echo "Usage  ./github_new.sh <token>"
    echo "Prefered to add space at begin for hiding execute command in history (token in args)"
    exit 1
fi

## DO NOT REMOVE space at begin: that for hide in history
curl -X POST -H "Accept: application/vnd.github.v3+json" -H "Authorization: token $token" -d '{"name": "my_test_api_gh", "visibility": "private", "private": true}' -s 'https://api.github.com/user/repos' | jq '.'

## Responses
### In case sucessfull created
#### 
 
### In case repository already exists
#### {"message":"Repository creation failed.","errors":[{"resource":"Repository","code":"custom","field":"name","message":"name already exists on this account"}],"documentation_url":"https://docs.github.com/rest/reference/repos#create-a-repository-for-the-authenticated-user"}

