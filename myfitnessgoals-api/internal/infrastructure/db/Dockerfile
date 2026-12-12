FROM migrate/migrate:v4.17.0

COPY migrations /migrations

ENTRYPOINT ["/bin/sh", "-c"]
CMD ["migrate -path /migrations -database \"$DATABASE_URL\" up"]
