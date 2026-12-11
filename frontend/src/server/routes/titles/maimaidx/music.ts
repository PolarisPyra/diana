import { Hono } from "hono"

import { Mai2StaticMusic } from "@/app/shared/types"
import { db } from "@/server/db"
import type { Row } from "@/server/db"
import { STATIC_TTL_MS, cached } from "@/server/utils/cache"
import { rethrowWithMessage } from "@/server/utils/error"

const MaimaiDXStaticMusic = new Hono().get("music", async c => {
	try {
		const rows = await cached("mai2_static_music", STATIC_TTL_MS, async () => {
			const [results] = await db.execute<(Mai2StaticMusic & Row)[]>(
				`WITH song_versions AS (
                -- Get the earliest version each song/chart combination appeared in
                SELECT
                    "songId",
                    "chartId",
                    MIN(version) as earliest_version
                FROM mai2_static_music
                WHERE version <= 21
                GROUP BY "songId", "chartId"
            )
            SELECT
                m."songId",
                m.title,
                m.artist,
                m.genre,
                m.difficulty,
                m."chartId",
                m."jacketPath",
                sv.earliest_version as version
            FROM song_versions sv
            INNER JOIN mai2_static_music m
                ON m."songId" = sv."songId"
                AND m."chartId" = sv."chartId"
                AND m.version = sv.earliest_version
            ORDER BY sv.earliest_version DESC, m.id DESC`
			)
			return results
		})
		return c.json(rows)
	} catch (error) {
		throw rethrowWithMessage("Failed to get static music", error)
	}
})

export { MaimaiDXStaticMusic }
