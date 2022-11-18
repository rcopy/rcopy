#!/bin/sh
token=$1
if [ -z "$token" ]
then
    echo "Usage  ./gitlab_remove.sh <token>"
    echo "Prefered to add space at begin for hiding execute command in history (token in args)"
    exit 1
fi


## DO NOT REMOVE space at begin: that for hide in history
 curl -s -X DELETE -H "PRIVATE-TOKEN: $token" "https://gitlab.com/api/v4/projects/dimkarp93%2Fmy_test_api_gh" | jq '.'

## Response

### In case succesfull remove
#### {"message": "202 Accepted"}

### In case project not exists
#### {"message": "404 Project Not Found"} 
