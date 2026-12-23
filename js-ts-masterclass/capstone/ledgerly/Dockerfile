FROM node:26.15.1-bookworm-slim AS sources
WORKDIR /srv
COPY . .
FROM sources AS build
RUN npm ci --no-audit --no-fund && npm run build -w @ledgerly/api -w @ledgerly/worker
RUN find capstone -name '*.test.js' -o -name '*.ts' -o -name '*.map' | xargs -r rm && rm -rf node_modules capstone/ledgerly/*/*/node_modules
FROM sources AS production
RUN npm ci --omit=dev --no-audit --no-fund --workspace=@ledgerly/api --workspace=@ledgerly/worker && rm -rf capstone/ledgerly/*/*/src
FROM node:26.15.1-bookworm-slim
WORKDIR /srv
ENV NODE_ENV=production
COPY --from=production /srv/ ./
COPY --from=build /srv/capstone/ ./capstone/
WORKDIR /srv/capstone/ledgerly
USER node
CMD ["node","apps/api/dist/main.js"]
