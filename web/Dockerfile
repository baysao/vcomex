# Phase 17 / EPC-14 (17-02) — web Next.js trên Node runtime.
# KHÔNG phải nginx-static: app là Next.js App Router (next build -> .next/,
# chạy bằng `next start`). Build context: ./web. Package manager: npm
# (package-lock.json; repo không có lockfile của tool khác nên chỉ dùng npm).

# ==========================================
# STAGE 1: Build Next.js
# ==========================================
FROM node:20-alpine AS builder

WORKDIR /app

# `next.config.js` doc `FCOM_API_ORIGIN` tai BUILD TIME va bake vao `.next`
# (rewrites khong doc lai env luc `next start` khi thieu file config).
# Mac dinh docker-safe: trong compose, web-trading phai goi order-engine
# qua ten service, KHONG phai localhost (localhost trong container la
# chinh no -> ECONNREFUSED 127.0.0.1:8080 / ::1:8080).
ARG FCOM_API_ORIGIN=http://order-engine:8080
ENV FCOM_API_ORIGIN=${FCOM_API_ORIGIN}

ENV NEXT_TELEMETRY_DISABLED=1

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build

# ==========================================
# STAGE 2: Production runner (node user có sẵn, uid 1000)
# ==========================================
FROM node:20-alpine AS runner

WORKDIR /app

ENV NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1 \
    PORT=3080 \
    HOSTNAME=0.0.0.0 \
    FCOM_API_ORIGIN=http://order-engine:8080

COPY --from=builder /app/package.json ./package.json
COPY --from=builder /app/node_modules ./node_modules
COPY --from=builder /app/.next ./.next
COPY --from=builder /app/next.config.js ./next.config.js
# Không copy public/: repo hiện chưa có web/public (next start chạy được
# mà không cần; khi có thư mục public thì thêm lại dòng COPY).

USER node
EXPOSE 3080

CMD ["npm", "start"]
