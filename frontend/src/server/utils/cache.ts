import type { Context } from "hono"

import { db } from "@/server/db"
import type { Row } from "@/server/db"

type Entry = { expires: number; value: Promise<unknown> }
const store = new Map<string, Entry>()

/**
 * In-process memo with a TTL. Concurrent callers share the same pending load,
 * and a failed load is evicted so the next call retries.
 */
export const cached = <T>(key: string, ttlMs: number, load: () => Promise<T>): Promise<T> => {
	const now = Date.now()
	const hit = store.get(key)
	if (hit && hit.expires > now) return hit.value as Promise<T>
	const value = load()
	store.set(key, { expires: now + ttlMs, value })
	value.catch(() => store.delete(key))
	return value
}

/** Static game data only changes when someone re-imports it, so a few minutes of staleness is fine. */
export const STATIC_TTL_MS = 10 * 60 * 1000

/** Whether the user may see songs locked behind disabled option packs (cozynet_web_permissions.status = 1). */
export const hasWebPermission = async (userId: number): Promise<boolean> => {
	const [rows] = await db.execute<({ status: number } & Row)[]>(
		`SELECT status FROM cozynet_web_permissions WHERE "user" = ?`,
		[userId]
	)
	return rows[0]?.status === 1
}

type UserEntry = { fingerprint: string; value: unknown }
const userStore = new Map<string, UserEntry>()
/** Score histories can be a few MB each, so keep only the most recently used ones. */
const USER_CACHE_MAX = 32

const PLAYLOG_TABLES = ["chuni_score_playlog", "ongeki_score_playlog", "mai2_playlog"] as const
type PlaylogTable = (typeof PLAYLOG_TABLES)[number]

/** Changes whenever the user's play history does (a new play or an import adds rows). */
const playlogFingerprint = async (table: PlaylogTable, userId: number): Promise<string> => {
	if (!PLAYLOG_TABLES.includes(table)) throw new Error(`unknown playlog table ${table}`)
	const [rows] = await db.execute<({ n: number; last: number } & Row)[]>(
		`SELECT count(*) AS n, COALESCE(MAX(id), 0) AS last FROM ${table} WHERE "user" = ?`,
		[userId]
	)
	return `${rows[0].n}.${rows[0].last}`
}

/**
 * Serves a user's score history from memory while it is unchanged, and lets the browser
 * revalidate with an ETag so an unchanged history costs one small query and no body.
 * Returns null when the client's copy is current; the caller should answer 304.
 * `variant` covers anything else the response depends on (for example the selected game version).
 */
export const cachedPlaylog = async <T>(
	c: Context,
	table: PlaylogTable,
	userId: number,
	variant: string,
	load: () => Promise<T>
): Promise<T | null> => {
	// The bucket makes cached copies roll over when static song data may have been re-imported.
	const bucket = Math.floor(Date.now() / STATIC_TTL_MS)
	const fingerprint = `${await playlogFingerprint(table, userId)}.${variant}.${bucket}`
	const etag = `W/"${table}-${userId}-${fingerprint}"`
	c.header("ETag", etag)
	c.header("Cache-Control", "private, no-cache")
	if (c.req.header("If-None-Match") === etag) return null

	const key = `${table}:${userId}`
	const hit = userStore.get(key)
	if (hit && hit.fingerprint === fingerprint) {
		userStore.delete(key)
		userStore.set(key, hit)
		return hit.value as T
	}
	const value = await load()
	userStore.delete(key)
	userStore.set(key, { fingerprint, value })
	while (userStore.size > USER_CACHE_MAX) userStore.delete(userStore.keys().next().value!)
	return value
}
