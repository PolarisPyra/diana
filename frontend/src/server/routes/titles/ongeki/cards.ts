import { Hono } from "hono"

import { db } from "@/server/db"
import { rethrowWithMessage } from "@/server/utils/error"
import type { DB } from "@/app/shared/types"
import type { Row } from "@/server/db"

const OngekiCardsRoutes = new Hono().get("/", async c => {
	try {
		const { userId } = c.payload

		const [cards] = await db.execute<(Row & DB.OngekiUserCard & DB.OngekiStaticCards)[]>(
			`SELECT
		sc."cardId",
		sc.name,
		sc."charaId",
		sc."nickName",
		sc.school,
		sc.attribute,
		sc.gakunen,
		sc.rarity,
		sc."cardNumber",
		sc."imagePath",
		sc."skillId",
		sc.opt,
		uc.id,
		uc."user",
		uc."digitalStock",
		uc."analogStock",
		uc.level,
		uc."maxLevel",
		uc.exp,
		uc."printCount",
		uc."useCount",
		uc."isNew",
		uc."kaikaDate",
		uc."choKaikaDate",
		uc."skillId",
		uc."isAcquired",
		uc.created
			FROM ongeki_static_cards sc
			INNER JOIN ongeki_user_card uc ON uc."cardId" = sc."cardId" AND uc."user" = ? AND (uc."isAcquired" = true OR uc."digitalStock" > 0 OR uc."analogStock" > 0)
			LEFT JOIN ongeki_static_opt o ON sc.opt = o.id
			LEFT JOIN cozynet_web_permissions dwp ON dwp."user" = ?
			WHERE sc."imagePath" IS NOT NULL AND (dwp.status = 1 OR o."isEnable" = true OR o.name = 'A000' OR o.name IS NULL)
		ORDER BY sc."cardId" DESC
				`,
			[userId, userId]
		)

		return c.json({ cards })
	} catch (error) {
		throw rethrowWithMessage("Failed to fetch Ongeki cards", error)
	}
})

export { OngekiCardsRoutes }
