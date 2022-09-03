#!/bin/sh
user=$1
password=$2
if [ -z "$user" ] || [ -z "$password" ]
then
    echo "Usage  ./bitbucket_list.sh <user> <password>"
    echo "Prefered to add space at begin for hiding execute command in history (password in args)"
    exit 1
fi

## DO NOT REMOVE space at begin: that for hide in history
 curl -s -X GET  'https://api.bitbucket.org/2.0/repositories?role=owner' -u "$user:$password" | jq '.'

