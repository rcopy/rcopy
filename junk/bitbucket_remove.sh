#!/bin/sh
user=$1
password=$2
if [ -z "$user" ] || [ -z "$password" ]
then
    echo "Usage  ./bitbucket_remove.sh <user> <password>"
    echo "Prefered to add space at begin for hiding execute command in history (password in args)"
    exit 1
fi

## DO NOT REMOVE space at begin: that for hide in history
 curl -s -X DELETE "https://api.bitbucket.org/2.0/repositories/${user}/my_test_api" -u "$user:$password" | jq '.'

## Responses
 
### In case repository successfully removed
#### <Empty content>

### In case repository doesn't exist
#### {"type": "error", "error": {"message": "You may not have access to this repository or it no longer exists in this workspace. If you think this repository exists and you have access, make sure you are authenticated."}}
