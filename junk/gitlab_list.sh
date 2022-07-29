#!/bin/sh
token=$1
if [ -z "$token" ]
then
    echo "Usage  ./gitlab_list.sh <token>"
    echo "Prefered to add space at begin for hiding execute command in history (token in args)"
    exit 1
fi


## DO NOT REMOVE space at begin: that for hide in history
 curl -s -H "PRIVATE-TOKEN: $token" "https://gitlab.com/api/v4/projects/dimkarp93%2Facm" | jq '.'

