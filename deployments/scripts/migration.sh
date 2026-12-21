#!/bin/bash

# Variables
MIGRATIONS_DIR="./deployments/migrations/"
UP_DIR="${MIGRATIONS_DIR}/up"

# Create directories if they don't exist
mkdir -p ${UP_DIR}


read -p "Reason for migration:" args;

if [ -z "$args" ]; then
  echo "reason for migration cannot be empty"
  exit 1
fi

FILE_NAME=$(date +%s_)$(echo ${args} | tr " " _ )
UP_FILE="${UP_DIR}/${FILE_NAME}.up.sql"

if [ -f ${UP_FILE} ]; then
    echo "${UP_FILE} exists."
    exit 1
fi


touch ${UP_FILE}


echo

echo "The following files have been created:"
echo "Up migration: ${UP_FILE}"
echo "Please add your migration details."