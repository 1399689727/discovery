#!/usr/bin/env bash


cat <<EOF | sudo tee /etc/yum.repos.d/influxdata.repo
[influxdata]
name = InfluxData Repository - Stable
baseurl = https://repos.influxdata.com/stable/\$basearch/main
enabled = 1
gpgcheck = 1
gpgkey = https://repos.influxdata.com/influxdata-archive_compat.key
EOF


# 20230531 问题：
# You have enabled checking of packages via GPG keys. This is a good thing.
# rpm --import public.gpg.key
# rpm --import https://repos.influxdata.com/influxdata-archive_compat.key

# yum-config-manager -y --add-repo https://repos.influxdata.com/rhel/7/x86_64/stable

yum -y install telegraf


# vi /etc/telegraf/telegraf.conf
# [[outputs.prometheus_client]]
#   ## Address to listen on.
#   listen = ":9273"

# systemctl restart telegraf
# systemctl status telegraf