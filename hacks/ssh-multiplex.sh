#!/usr/bin/env bash

mkdir -p /tmp/cadock-ssh
chmod 700 /tmp/cadock-ssh

ssh \
  -o BatchMode=yes \
  -o ConnectTimeout=10 \
  -o ControlMaster=auto \
  -o ControlPersist=3s \
  -o ControlPath=/tmp/cadock-ssh/%C \
  root@10.231.114.25 \
  true

ssh \
  -O check \
  -o ControlPath=/tmp/cadock-ssh/%C \
  root@10.231.114.25

sleep 5

ssh \
  -O check \
  -o ControlPath=/tmp/cadock-ssh/%C \
  root@10.231.114.25
