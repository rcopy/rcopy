#!/bin/sh
token=$1
if [ -z "$token" ]
then
    echo "Usage  ./github_list.sh <token>"
    echo "Prefered to add space at begin for hiding execute command in history (token in args)"
    exit 1
fi
x

## DO NOT REMOVE space at begin: that for hide in history
 curl -H "Accept: application/vnd.github.v3+json" -H "Authorization: token $token" -s 'https://api.github.com/user/repos' | jq '.'
