// Benchmarks every read endpoint in-process against DATABASE_URL.
// Usage: tsx scripts/bench.ts [userId] [iterations]
import { Hono } from "hono"
import { HTTPException } from "hono/http-exception"

import { db } from "../src/server/db"
import { Routes } from "../src/server/routes"
import { getUserGameVersions } from "../src/server/utils/versions"

const userId = Number(process.argv[2] ?? 10000)
const iters = Number(process.argv[3] ?? 20)

const conn = await db.getConnection()
const versions = await getUserGameVersions(userId, conn)
conn.release()
const [[u]] = await db.execute<any[]>(`SELECT username, permissions FROM aime_user WHERE id = ?`, [userId])
const [[cm]] = await db.execute<any[]>(`SELECT "musicId", level FROM chuni_score_best WHERE "user" = ? LIMIT 1`, [
	userId
])
const [[om]] = await db.execute<any[]>(`SELECT "musicId", level FROM ongeki_score_best WHERE "user" = ? LIMIT 1`, [
	userId
])

const app = new Hono()
	.onError((err, c) => c.json({ error: err.message }, err instanceof HTTPException ? err.status : 500))
	.use(async (c, next) => {
		c.payload = { userId, username: u.username, permissions: 255, versions } as any
		await next()
	})
	.route("/api", Routes)

const params: Record<string, string> = {
	":musicId": "",
	":chartId": "",
	":id": String(userId)
}
const reqs: { method: string; path: string; body?: unknown }[] = []
const seen = new Set<string>()
for (const r of Routes.routes) {
	const key = r.method + r.path
	if (seen.has(key)) continue
	seen.add(key)
	if (r.method === "GET") {
		let p = r.path
		if (p.includes("score-leaderboard")) {
			const m = p.startsWith("/chunithm") ? cm : om
			if (!m) continue
			p = p.replace(":musicId", String(m.musicId)).replace(":chartId", String(m.level))
		}
		if (p.includes("/userbox/avatar/:id")) p = p.replace(":id", "1")
		p = p.replace(":id", String(userId))
		if (p.includes(":")) continue
		reqs.push({ method: "GET", path: p })
	} else if (r.method === "POST" && r.path.endsWith("/search")) {
		reqs.push({ method: "POST", path: r.path, body: { query: "", page: 1, pageSize: 50 } })
	}
}
if (process.env.ONLY)
	for (let i = reqs.length - 1; i >= 0; i--) if (!new RegExp(process.env.ONLY).test(reqs[i].path)) reqs.splice(i, 1)

const once = async (q: (typeof reqs)[number]) => {
	const t = performance.now()
	const res = await app.request("/api" + q.path, {
		method: q.method,
		headers: q.body ? { "content-type": "application/json" } : {},
		body: q.body ? JSON.stringify(q.body) : undefined
	})
	await res.arrayBuffer()
	return { ms: performance.now() - t, status: res.status }
}

const out: string[] = []
const all: number[] = []
for (const q of reqs) {
	await once(q)
	await once(q)
	const t: number[] = []
	let status = 0
	for (let i = 0; i < iters; i++) {
		const r = await once(q)
		t.push(r.ms)
		status = r.status
	}
	t.sort((a, b) => a - b)
	all.push(...t)
	const p = (x: number) => t[Math.min(t.length - 1, Math.ceil(x * t.length) - 1)]
	out.push(
		[p(0.95).toFixed(1).padStart(8), p(0.5).toFixed(1).padStart(8), String(status).padStart(4), q.method, q.path].join(
			" "
		)
	)
}
out.sort((a, b) => parseFloat(b) - parseFloat(a))
console.log("     p95      p50 code route")
console.log(out.join("\n"))
all.sort((a, b) => a - b)
console.log("overall p95", all[Math.ceil(0.95 * all.length) - 1].toFixed(1), "ms over", all.length, "requests")
process.exit(0)
