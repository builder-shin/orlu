package com.orlu.helpers.database_extension

import com.facebook.react.bridge.Arguments
import com.facebook.react.bridge.ReadableMap
import com.orlu.helpers.mapCursor
import com.nozbe.watermelondb.WMDatabase

fun findTeam(db: WMDatabase?, teamId: String): Boolean {
    if (db != null) {
        val team = find(db, "Team", teamId)
        return team != null
    }
    return false
}

fun findMyTeam(db: WMDatabase?, teamId: String): Boolean {
    if (db != null) {
        val team = find(db, "MyTeam", teamId)
        return team != null
    }
    return false
}

fun queryMyTeams(db: WMDatabase?): ArrayList<ReadableMap>? {
    db?.rawQuery("SELECT * FROM MyTeam")?.use { cursor ->
        val results = ArrayList<ReadableMap>()
        if (cursor.count > 0) {
            while(cursor.moveToNext()) {
                val map = Arguments.createMap()
                map.mapCursor(cursor)
                results.add(map)
            }
        }

        return results
    }
    return null
}

private fun ReadableMap.hasValue(key: String) = hasKey(key) && !isNull(key)

fun insertTeam(db: WMDatabase, team: ReadableMap): Boolean {
    val id = team.getString("id")?.takeIf { it.isNotBlank() } ?: return false
    if (team.hasValue("delete_at") && team.getDouble("delete_at") > 0) {
        return false
    }

    db.execute(
            """
            INSERT INTO Team (
                id, is_allow_open_invite, description, display_name, name, update_at, type, allowed_domains,
                is_group_constrained, last_team_icon_updated_at, invite_id, _changed, _status
            ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '', 'created')
            ON CONFLICT(id) DO NOTHING
            """.trimIndent(),
            arrayOf(
                    id, team.hasValue("allow_open_invite") && team.getBoolean("allow_open_invite"),
                    team.getString("description").orEmpty(), team.getString("display_name").orEmpty(),
                    team.getString("name").orEmpty(), if (team.hasValue("update_at")) team.getDouble("update_at") else 0,
                    team.getString("type") ?: "O", team.getString("allowed_domains").orEmpty(),
                    team.hasValue("group_constrained") && team.getBoolean("group_constrained"),
                    if (team.hasValue("last_team_icon_update")) team.getDouble("last_team_icon_update") else 0,
                    team.getString("invite_id").orEmpty()
            )
    )
    return true
}

fun insertMyTeam(db: WMDatabase, myTeam: ReadableMap): Boolean {
    val teamId = myTeam.getString("team_id")?.takeIf { it.isNotBlank() } ?: return false
    val currentUserId = queryCurrentUserId(db)?.takeIf { it.isNotBlank() } ?: return false
    if (myTeam.getString("user_id") != currentUserId ||
            (myTeam.hasValue("delete_at") && myTeam.getDouble("delete_at") > 0)) {
        return false
    }
    val roles = myTeam.getString("roles").orEmpty()
    val schemeAdmin = myTeam.hasValue("scheme_admin") && myTeam.getBoolean("scheme_admin")

    db.transaction {
        db.execute(
                """
                INSERT INTO MyTeam (id, roles, _changed, _status) VALUES (?, ?, '', 'created')
                ON CONFLICT(id) DO NOTHING
                """.trimIndent(),
                arrayOf(teamId, roles)
        )
        db.execute(
                """
                INSERT INTO TeamMembership (id, team_id, user_id, scheme_admin, _changed, _status)
                VALUES (?, ?, ?, ?, '', 'created') ON CONFLICT(id) DO NOTHING
                """.trimIndent(),
                arrayOf("$teamId-$currentUserId", teamId, currentUserId, schemeAdmin)
        )
    }
    return true
}
