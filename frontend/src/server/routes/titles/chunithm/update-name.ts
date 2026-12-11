import { Hono } from "hono"
import { z } from "zod"

import { db } from "@/server/db"
import { validateJson } from "@/server/middleware/validator"
import { rethrowWithMessage } from "@/server/utils/error"
import type { ResultHeader } from "@/server/db"

const UsernameRoutes = new Hono().post(
	"update",
	validateJson(
		z.object({
			userName: z.string().trim().min(1).max(32)
		})
	),
	async c => {
		try {
			const { userId, versions } = c.payload
			const { userName } = c.req.valid("json")
			const version = versions.chunithm_version

			const [update] = await db.execute<ResultHeader>(
				`
           UPDATE chuni_profile_data
           SET "userName" = ?
           WHERE "user" = ?
           AND version = ?`,
				[userName, userId, version]
			)

			return c.json(update)
		} catch (error) {
			throw rethrowWithMessage("Failed to update username", error)
		}
	}
)

export { UsernameRoutes }
