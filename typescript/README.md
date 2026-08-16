# TypeScript Express API

## Setup

```bash
npm init -y
npm install express zod
npm install -D typescript @types/express
npx tsc --init
```

## Build & Run

```bash
npx tsc
node dist/server.js
```

Server: `http://localhost:3000` -> line 34 of server.ts

## Test

Valid:

```bash
curl.exe -X POST http://localhost:3000/users -H "Content-Type: application/json" -d '{\"name\":\"Alice\",\"age\":25}'
```

Invalid:

```bash
curl.exe -X POST http://localhost:3000/users -H "Content-Type: application/json" -d '{\"name\":\"Alice\",\"age\":-5}'
```
