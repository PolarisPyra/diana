import { Hono } from "hono"

import { DB } from "@/app/shared/types"
import { Mai2Playlog } from "@/app/shared/types"
import { db } from "@/server/db"
import type { Row } from "@/server/db"
import { cachedPlaylog } from "@/server/utils/cache"
import { rethrowWithMessage } from "@/server/utils/error"

const MaimaiDXProfileRoutes = new Hono()
	.get("", async c => {
		try {
			const { userId, versions } = c.payload
			const version = versions.maimaidx_version

			const [profileResults] = await db.execute<(DB.Mai2ProfileDetail & Row)[]>(
				`
					SELECT
						mpd.*
					FROM mai2_profile_detail mpd
					WHERE mpd."user" = ? AND mpd.version = ?
				`,
				[userId, version]
			)

			return c.json(profileResults[0] || null)
		} catch (error) {
			throw rethrowWithMessage("Failed to get profile data", error)
		}
	})
	.get("playlog", async c => {
		try {
			const { userId } = c.payload

			const results = await cachedPlaylog(c, "mai2_playlog", userId, "", async () => {
				const [rows] = await db.execute<(Mai2Playlog & Row)[]>(
					`WITH song_versions AS (
						SELECT
							"songId",
							"chartId",
							MIN(version) as version
						FROM mai2_static_music
						GROUP BY "songId", "chartId"
					)
					SELECT
						mp.id,
						mp."musicId",
						mp.level,
						mp."maxCombo",
						mp."isClear",
						mp."userPlayDate",
						mp.achievement,
						mp.deluxscore,
						mp."comboStatus",
						mp."syncStatus",
						msm.title,
						msm.difficulty,
						msm.genre,
						msm.artist,
						sv.version as "songVersion"
					FROM mai2_playlog mp
					INNER JOIN song_versions sv
						ON mp."musicId" = sv."songId"
						AND mp.level = sv."chartId"
					INNER JOIN mai2_static_music msm
						ON mp."musicId" = msm."songId"
						AND mp.level = msm."chartId"
						AND msm.version = sv.version
					WHERE mp."user" = ?
					ORDER BY mp."userPlayDate" DESC`,
					[userId]
				)
				return rows
			})
			if (results === null) return c.body(null, 304)

			return c.json(results)
		} catch (error) {
			throw rethrowWithMessage("Failed to get playlog", error)
		}
	})

export { MaimaiDXProfileRoutes }
