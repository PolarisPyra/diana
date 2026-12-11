import { Hono } from "hono"

import { DB } from "@/app/shared/types"
import { db } from "@/server/db"
import type { Row } from "@/server/db"
import { cachedPlaylog } from "@/server/utils/cache"
import { rethrowWithMessage } from "@/server/utils/error"

const ChunithmProfileRoutes = new Hono()
	.get("", async c => {
		try {
			const { userId, versions } = c.payload
			const version = versions.chunithm_version

			const [profileResults] = await db.execute<(DB.ChuniProfileData & Row)[]>(
				`
					SELECT
						cpd.*
					FROM chuni_profile_data cpd
					WHERE cpd."user" = ? AND cpd.version = ?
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

			const results = await cachedPlaylog(c, "chuni_score_playlog", userId, "", async () => {
				const [rows] = await db.execute<(DB.ChuniScorePlaylog & Row)[]>(
					`SELECT
						ul.id,
						ul."maxCombo",
						ul."isFullCombo",
						ul."userPlayDate",
						ul."playerRating",
						ul."musicId",
						ul."isAllJustice",
						ul.score,
						ul."judgeHeaven",
						ul."judgeGuilty",
						ul."judgeJustice",
						ul."judgeAttack",
						ul."judgeCritical",
						ul."isClear",
						ul."romVersion",
						ul."skillId",
						ul."isNewRecord",
						ul."fullChainKind",
						best."scoreMax" as "bestScoreMax",
						best."missCount" as "bestMissCount",
						best."maxComboCount" as "bestMaxComboCount",
						best."isFullCombo" as "bestIsFullCombo",
						best."isAllJustice" as "bestIsAllJustice",
						best."isSuccess" as "bestIsSuccess",
						music."chartId",
						music.title,
						music.level,
						music.genre,
						music."jacketPath",
						music.artist,
						sv.earliest_version as "songVersion",
						ls.name as "skillName",
						ls."categoryName",
						CASE
							WHEN ul."placeId" IS NULL
								AND ul."placeName" IS NULL
								AND ul."characterId" IS NULL
							THEN 1
							ELSE 0
						END AS "isImported"
					FROM chuni_score_playlog ul
					LEFT JOIN chuni_score_best best
						ON best."user" = ul."user"
						AND best."musicId" = ul."musicId"
						AND best.level = ul.level
					CROSS JOIN LATERAL (
						SELECT MAX(version) AS latest_version, MIN(version) AS earliest_version
						FROM chuni_static_music
						WHERE "songId" = ul."musicId" AND "chartId" = ul.level
					) sv
					INNER JOIN chuni_static_music music
						ON ul."musicId" = music."songId"
						AND ul.level = music."chartId"
						AND music.version = sv.latest_version
					LEFT JOIN LATERAL (
						SELECT name, "categoryName"
						FROM cozynet_static_chuni_skill
						WHERE "skillId" = ul."skillId"
						ORDER BY version DESC
						LIMIT 1
					) ls ON true
					WHERE ul."user" = ?
					ORDER BY ul."userPlayDate" DESC
					`,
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

export { ChunithmProfileRoutes }
