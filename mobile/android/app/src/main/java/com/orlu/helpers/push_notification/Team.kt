package com.orlu.helpers.push_notification

import com.facebook.react.bridge.ReadableMap
import com.orlu.helpers.PushNotificationDataRunnable
import com.orlu.helpers.database_extension.findMyTeam
import com.orlu.helpers.database_extension.findTeam
import com.nozbe.watermelondb.WMDatabase

suspend fun PushNotificationDataRunnable.Companion.fetchTeamIfNeeded(db: WMDatabase, serverUrl: String, teamId: String): Pair<ReadableMap?, ReadableMap?> {
    return try {
        var team: ReadableMap? = null
        var myTeam: ReadableMap? = null
        val teamExists = findTeam(db, teamId)
        val myTeamExists = findMyTeam(db, teamId)
        // The JavaScript notification handler joins memberships to the team payload.
        if (!teamExists || !myTeamExists) {
            team = fetch(serverUrl, "/api/v4/teams/$teamId")?.getMap("data")
        }

        if (!myTeamExists) {
            myTeam = fetch(serverUrl, "/api/v4/teams/$teamId/members/me")?.getMap("data")
        }

        Pair(team, myTeam)
    } catch (e: Exception) {
        e.printStackTrace()
        Pair(null, null)
    }
}
