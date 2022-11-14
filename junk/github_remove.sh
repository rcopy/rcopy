#!/bin/sh
token=$1
if [ -z "$token" ]
then
    echo "Usage  ./github_remove.sh <token>"
    echo "Prefered to add space at begin for hiding execute command in history (token in args)"
    exit 1
fi

## DO NOT REMOVE space at begin: that for hide in history
 curl -X DELETE -H "Accept: application/vnd.github.v3+json" -H "Authorization: token $token" -s 'https://api.github.com/repos/dimkarp93/my_test_api' | jq '.'


## Responses
### In case successfull delete repository
#### <Empty content>
 
### In case repository doesn't exist
#### {"message":"Not Found","documentation_url":"https://docs.github.com/rest/reference/repos#delete-a-repository"}

