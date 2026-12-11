#!/bin/bash

now="$(date +%s)"
echo "##teamcity[setParameter name='env.BUILD_START_TIME' value='$now']"
