#!/bin/bash
docker build . -t skudsaver
docker save -o skudsaver.docker skudsaver
