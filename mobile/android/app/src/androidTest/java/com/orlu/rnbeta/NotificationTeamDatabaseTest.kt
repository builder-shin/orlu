package com.orlu.rnbeta

import android.database.sqlite.SQLiteConstraintException
import android.database.sqlite.SQLiteDatabase
import android.net.Uri
import androidx.test.platform.app.InstrumentationRegistry
import com.facebook.react.bridge.JavaOnlyMap
import com.nozbe.watermelondb.WMDatabase
import com.orlu.helpers.database_extension.insertMyTeam
import com.orlu.helpers.database_extension.insertTeam
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Before
import org.junit.Test
import java.io.File

class NotificationTeamDatabaseTest {
    private lateinit var db: WMDatabase
    private lateinit var file: File

    @Before
    fun setUp() {
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        val directory = File(context.cacheDir, "membership-tests/databases").apply { mkdirs() }
        file = File.createTempFile("fixture", ".db", directory)
        db = WMDatabase.buildDatabase(Uri.fromFile(file).toString(), context, SQLiteDatabase.OPEN_READWRITE)
        db.execute("CREATE TABLE System (id PRIMARY KEY, value)")
        db.execute("INSERT INTO System VALUES ('currentUserId', 'user')")
        db.execute("CREATE TABLE MyTeam (id PRIMARY KEY, roles, _changed, _status)")
        db.execute("CREATE TABLE TeamMembership (id PRIMARY KEY, team_id, user_id, scheme_admin, _changed, _status)")
        db.execute("""CREATE TABLE Team (id PRIMARY KEY, is_allow_open_invite, description, display_name, name,
            update_at, type, allowed_domains, is_group_constrained, last_team_icon_updated_at, invite_id, _changed, _status)""")
    }

    @After
    fun tearDown() {
        db.close()
        SQLiteDatabase.deleteDatabase(file)
    }

    private fun count(sql: String): Int = db.rawQuery(sql).use {
        it.moveToFirst()
        it.getInt(0)
    }

    private fun member(teamId: String?, userId: String = "user") = JavaOnlyMap.of(
            "team_id", teamId, "user_id", userId, "roles", "team_user", "scheme_admin", true,
    )

    @Test
    fun storesTeamAndMembershipFromApiPayloadOnce() {
        val team = JavaOnlyMap.of("id", "team", "name", "sample", "group_constrained", null)
        repeat(2) {
            assertTrue(insertTeam(db, team))
            assertTrue(insertMyTeam(db, member("team")))
        }
        assertEquals(1, count("SELECT count(*) FROM Team WHERE id='team' AND is_group_constrained=0 AND last_team_icon_updated_at=0"))
        assertEquals(1, count("SELECT count(*) FROM MyTeam WHERE id='team' AND roles='team_user'"))
        assertEquals(1, count("SELECT count(*) FROM TeamMembership WHERE id='team-user' AND team_id='team' AND user_id='user' AND scheme_admin=1"))
    }

    @Test
    fun rejectsMissingBlankAndOtherUsersMemberships() {
        assertFalse(insertMyTeam(db, JavaOnlyMap.of("user_id", "user")))
        assertFalse(insertMyTeam(db, member(null)))
        assertFalse(insertMyTeam(db, member(" ")))
        assertFalse(insertMyTeam(db, member("team", "other")))
        assertFalse(insertMyTeam(db, member("team").apply { putDouble("delete_at", 1.0) }))
        assertEquals(0, count("SELECT count(*) FROM MyTeam"))
        assertEquals(0, count("SELECT count(*) FROM TeamMembership"))
    }

    @Test
    fun secondInsertFailureRollsBackFirstInsert() {
        db.execute("""CREATE TRIGGER reject_membership BEFORE INSERT ON TeamMembership
            BEGIN SELECT RAISE(ABORT, 'fixture'); END""")
        try {
            insertMyTeam(db, member("team"))
            fail("Expected membership insert to fail")
        } catch (expected: SQLiteConstraintException) {
            assertEquals(0, count("SELECT count(*) FROM MyTeam"))
        }
    }
}
