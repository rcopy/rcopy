#!/bin/sh
user=$1
password=$2
if [ -z "$user" ] || [ -z "$password" ]
then
    echo "Usage  ./bitbucket_new.sh <user> <password>"
    echo "Prefered to add space at begin for hiding execute command in history (password in args)"
    exit 1
fi

## DO NOT REMOVE space at begin: that for hide in history
 curl -s -X POST -H 'Content-Type: application/json' "https://api.bitbucket.org/2.0/repositories/${user}/my_test_api_bb" -u "$user:$password" -d '{"scm": "git", "is_private": "true"}' | jq '.'

## Responses
### In case repository succesfully crated
#### {"type": "repository", "full_name": "dimkarp93/my_test_api", {"links": "clone": [{"name": "https", "href": "https://dimkarp93@bitbucket.org/dimkarp93/my_test_api.git"}, {"name": "ssh", "href": "git@bitbucket.org:dimkarp93/my_test_api.git"}]}, "name": "my_test_api", "slug": "my_test_api", "description": "", "is_private": true}
 
### In case repository already exists
#### {"type": "error", "error": {"message": "Repository with this Slug and Owner already exists.", "fields": {"name": ["You already have a repository with this name."]}}}
