# A Dockerfile can use multiple base images.
FROM --platform=$BUILDPLATFORM docker.io/library/node:18-alpine AS web
from python:3.9-slim
FROM golang:1.24.2-bookworm@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
FROM ruby:latest
FROM php
FROM python@sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
FROM node:${NODE_VERSION}
FROM ${BASE_IMAGE}
FROM registry.example/node:18
FROM docker.io/other/python:3.12
FROM web
RUN printf '%s\n' 'FROM node:19'
FROM --platform=linux/amd64 \
    docker.io/library/ruby:3.3

FROM node:22
RUN cat <<EOF > other.Dockerfile
FROM node:12
EOF
RUN echo '<<NOT_A_HEREDOC'
COPY <<'FIRST' <<-"SECOND" /work/
FROM node:13
FIRST
	FROM node:14
	SECOND
FROM python:3.12
