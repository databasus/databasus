import json
import time
import uuid

from api_response import get_api_object
from application_screens import (
    Account,
    create_workspace,
    open_application,
    read_browser_storage,
    sign_in,
)
from playwright.sync_api import Cookie, Page, expect

SESSION_COOKIE_NAME = "databasus_session"

PREFERENCES_SURVIVING_SIGN_OUT = {
    "databasus-locale": "fr",
    "databasus-theme": "dark",
    "lastVersionReload": "123",
}


class TestSignIn:
    def test_signs_in_and_out_without_a_password_reset_when_no_mail_server_is_configured(
        self, page: Page, instance_admin: Account
    ) -> None:
        open_application(page)

        expect(page.get_by_role("button", name="Sign in", exact=True)).to_be_visible()
        expect(page.get_by_role("button", name="Forgot password?", exact=True)).to_have_count(0)
        expect(page.get_by_text("Continue with GitHub", exact=True)).to_have_count(0)
        expect(page.get_by_text("Continue with Google", exact=True)).to_have_count(0)
        expect(page.locator("iframe[src*='challenges.cloudflare.com']")).to_have_count(0)

        sign_in(page, instance_admin)

        profile_button = page.get_by_role("link", name="Profile", exact=True)
        expect(profile_button).to_be_visible()

        session_cookie = _find_session_cookie(page)
        assert session_cookie is not None
        is_http_only = session_cookie["httpOnly"]
        assert is_http_only is True
        is_visible_to_page_scripts = _is_visible_to_page_scripts(page, session_cookie["value"])
        assert is_visible_to_page_scripts is False

        create_workspace(page, f"Signing out {uuid.uuid4()}")

        assert page.evaluate("() => localStorage.getItem('selected_workspace_id')") is not None

        profile_button.click()

        expect(page.get_by_role("textbox", name="Email", exact=True)).to_have_value(
            instance_admin.email
        )

        page.evaluate(
            """(preferences) => {
                localStorage.setItem('selectedDatabaseId_previous-workspace', 'previous-database');
                localStorage.setItem('logicalBackupListFilter', '{"statuses":["FAILED"]}');
                localStorage.setItem('physicalBackupsFilters', '{"types":["FULL"]}');
                for (const [key, value] of Object.entries(preferences)) {
                    localStorage.setItem(key, value);
                }
            }""",
            {
                **PREFERENCES_SURVIVING_SIGN_OUT,
                "githubLatestVersion": json.dumps(
                    {"version": "0.0.0", "fetchedAt": int(time.time() * 1000)}
                ),
            },
        )
        page.get_by_role("button", name="Sign out", exact=True).click()

        expect(page.get_by_role("button", name="Sign in", exact=True)).to_be_visible()

        assert _find_session_cookie(page) is None
        assert read_browser_storage(page, "databasus_user_id") is None
        ended_session_status = _read_workspaces_status_with_cookie(page, session_cookie["value"])
        assert ended_session_status == 401

        remaining_storage_keys = page.evaluate("() => Object.keys(localStorage).sort()")

        assert remaining_storage_keys == sorted(
            [*PREFERENCES_SURVIVING_SIGN_OUT, "githubLatestVersion"]
        )

        cache = read_browser_storage(page, "githubLatestVersion")
        assert cache is not None
        public_version_cache = get_api_object(json.loads(cache))
        assert isinstance(public_version_cache["version"], str)
        assert isinstance(public_version_cache["fetchedAt"], int)

        surviving_preferences = page.evaluate(
            "(keys) => Object.fromEntries(keys.map(key => [key, localStorage.getItem(key)]))",
            list(PREFERENCES_SURVIVING_SIGN_OUT),
        )

        assert surviving_preferences == PREFERENCES_SURVIVING_SIGN_OUT


def _find_session_cookie(page: Page) -> Cookie | None:
    return next(
        (cookie for cookie in page.context.cookies() if cookie["name"] == SESSION_COOKIE_NAME),
        None,
    )


def _is_visible_to_page_scripts(page: Page, session_token: str) -> bool:
    is_visible: object = page.evaluate(
        """(token) => [
            document.cookie,
            ...Object.values(localStorage),
            ...Object.values(sessionStorage),
        ].some((value) => value.includes(token))""",
        session_token,
    )
    assert isinstance(is_visible, bool)

    return is_visible


def _read_workspaces_status_with_cookie(page: Page, session_token: str) -> int:
    """Sends the cookie of an ended session explicitly, because the browser no longer holds it."""
    origin: object = page.evaluate("() => location.origin")
    assert isinstance(origin, str)

    response = page.request.get(
        f"{origin}/api/v1/workspaces",
        headers={"Cookie": f"{SESSION_COOKIE_NAME}={session_token}"},
    )

    return response.status
