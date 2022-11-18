#!/bin/sh
token=$1
if [ -z "$token" ]
then
    echo "Usage  ./gitlab_new.sh <token>"
    echo "Prefered to add space at begin for hiding execute command in history (token in args)"
    exit 1
fi


## DO NOT REMOVE space at begin: that for hide in history
 curl -s -X POST -H 'Content-Type: application/json' -H "PRIVATE-TOKEN: $token" -d '{"name": "my_test_api_gl", "visibility": "private"}' "https://gitlab.com/api/v4/projects" | jq '.'

## Response

### In case succesfull created
#### {"id":41057813,"description":null,"name":"my_api_test","name_with_namespace":"Dmitry Karpenko / my_api_test","path":"my_api_test","path_with_namespace":"dimkarp93/my_api_test","created_at":"2022-11-14T21:38:36.431Z","default_branch":"main","tag_list":[],"topics":[],"ssh_url_to_repo":"git@gitlab.com:dimkarp93/my_api_test.git","http_url_to_repo":"https://gitlab.com/dimkarp93/my_api_test.git","web_url":"https://gitlab.com/dimkarp93/my_api_test"}

### In case already exists
#### {"message":{"name":["has already been taken"],"path":["has already been taken"]}}
