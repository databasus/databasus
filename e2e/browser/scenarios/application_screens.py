import json
import re
from dataclasses import dataclass

from api_response import get_api_object
from playwright.sync_api import Locator, Page, expect

GITHUB_REPOSITORY_ADDRESS = "https://api.github.com/repos/databasus/databasus"
ADMINISTERS_NOTICE = "This is the first account on this instance, so it will administer it."


ONBOARDING_STEP_TITLES = {
    "LANGUAGE": "Choose the interface language",
    "SETUP_CHOICE": "How would you like to start?",
    "MASTER_KEY": "Save the master key",
    "SERVER_LOSS": "Databasus backs itself up, so you can restore it on another server",
    "CLOUD_LOSS": "You can back up to 2 or more storages at once, so you don't depend on one cloud or region",
}
LONGEST_ONBOARDING_STEP_WAIT_MILLISECONDS = 30_000
INSTANCE_BACKUP_STATUS_PATH = "/api/v1/instance-backup-statuses"


@dataclass(frozen=True)
class Account:
    email: str
    password: str
    is_root_admin: bool = False


def open_application(page: Page) -> None:
    page.route(GITHUB_REPOSITORY_ADDRESS, lambda route: route.fulfill(json={"stargazers_count": 0}))
    page.route(
        f"{GITHUB_REPOSITORY_ADDRESS}/releases/latest",
        lambda route: route.fulfill(json={"tag_name": "dev"}),
    )
    # Installed time flows at the normal rate; only the onboarding moves it forward, so each
    # sign-up does not wait out every onboarding step in real time.
    page.clock.install()
    page.goto("/")


def application_banner(page: Page) -> Locator:
    """A dialog header is a banner too, and dialogs are portalled to the end of the page, so the
    application header is the first banner."""
    return page.get_by_role("banner").first


def register_first_account(page: Page, account: Account, *, stop_at_choice: bool = False) -> None:
    notice = page.get_by_text(ADMINISTERS_NOTICE)
    expect(notice).to_be_visible()

    page.get_by_label("Your name").fill("Instance Admin")
    page.get_by_label("Your email").fill(account.email)
    page.get_by_label("Password", exact=True).fill(account.password)
    page.get_by_label("Confirm password").fill(account.password)
    page.get_by_role("button", name="Sign up", exact=True).click()

    expect(application_banner(page).or_(_onboarding(page))).to_be_visible()
    if stop_at_choice:
        page.get_by_role("button", name="Next", exact=True).click()
        expect(
            page.get_by_role("heading", name=ONBOARDING_STEP_TITLES["SETUP_CHOICE"])
        ).to_be_visible()
        return
    complete_onboarding(page)


def sign_in(page: Page, account: Account, *, should_complete_onboarding: bool = True) -> None:
    page.get_by_placeholder("your@email.com").fill(account.email)
    page.get_by_placeholder("********", exact=True).fill(account.password)
    page.get_by_role("button", name="Sign in", exact=True).click()

    if not account.is_root_admin or not should_complete_onboarding:
        expect(application_banner(page)).to_be_visible()
        return

    expect(application_banner(page).or_(_onboarding(page))).to_be_visible()
    complete_onboarding(page)


def _onboarding(page: Page) -> Locator:
    titles = "|".join(re.escape(title) for title in ONBOARDING_STEP_TITLES.values())
    return page.get_by_role("heading", name=re.compile(f"^(?:{titles})$"), level=1)


def _read_pending_onboarding_steps(page: Page) -> list[str]:
    pending_steps = read_api(page, INSTANCE_BACKUP_STATUS_PATH).get("pendingOnboardingSteps")
    assert isinstance(pending_steps, list)
    assert all(isinstance(step, str) for step in pending_steps)
    return [str(step) for step in pending_steps]


def _download_master_key(page: Page) -> None:
    with page.expect_download() as download_info:
        page.get_by_role("button", name="Download", exact=True).click()
    assert download_info.value.failure() is None
    assert download_info.value.suggested_filename == "databasus-master-key.txt"


def complete_onboarding(page: Page) -> None:
    """Root admin sees the onboarding instead of the application while any onboarding step is
    pending, one step at a time in their fixed order. The language step marks the current
    language and lets root admin go on at once. The key step needs the current key copied or
    downloaded; the key step keeps its action locked for 15 seconds after it appears and each
    explanation step for 30 seconds, which the browser clock skips. Each action records its step
    as completed, so no browser shows that step again."""
    pending_steps = _read_pending_onboarding_steps(page)

    if not pending_steps:
        expect(_onboarding(page)).to_be_hidden()
        return

    for index, step in enumerate(pending_steps):
        heading = page.get_by_role(
            "heading", name=ONBOARDING_STEP_TITLES[step], exact=True, level=1
        )
        expect(heading).to_be_visible()

        if step == "MASTER_KEY":
            action_name = "I've saved it in a safe place"
        elif index == len(pending_steps) - 1:
            action_name = "Open Databasus"
        elif step == "SETUP_CHOICE":
            action_name = "Continue Databasus setup"
        else:
            action_name = "Next"
        action = page.get_by_role("button", name=re.compile(f"^{re.escape(action_name)}"))

        if step == "SETUP_CHOICE":
            action.click()
            expect(heading).to_be_hidden()
            continue

        if step == "LANGUAGE":
            english_tile = page.get_by_role("button", name="English", exact=True)
            expect(english_tile).to_have_attribute("aria-pressed", "true")
            expect(action).to_be_enabled()
            action.click()
            expect(heading).to_be_hidden()
            continue

        expect(action).to_be_disabled()

        if step == "MASTER_KEY":
            _download_master_key(page)

        page.clock.fast_forward(LONGEST_ONBOARDING_STEP_WAIT_MILLISECONDS + 1_000)
        expect(action).to_have_text(action_name)
        expect(action).to_be_enabled()
        action.click()
        expect(heading).to_be_hidden()

    expect(application_banner(page)).to_be_visible()
    assert _read_pending_onboarding_steps(page) == []


def create_workspace(page: Page, name: str) -> None:
    workspace_selector = page.get_by_role("combobox", name="Selected workspace")
    create_workspace_button = application_banner(page).get_by_role(
        "button", name="Create workspace", exact=True
    )

    expect(workspace_selector.or_(create_workspace_button)).to_be_visible()

    if workspace_selector.is_visible():
        workspace_selector.focus()
        workspace_selector.press("ArrowDown")
        page.get_by_role("button", name="Create new workspace").click()
    else:
        create_workspace_button.click()

    dialog = page.get_by_role("dialog", name="Create workspace", exact=True)
    dialog.get_by_role("textbox", name="Workspace name", exact=True).fill(name)
    with page.expect_response(
        lambda response: (
            response.request.method == "POST" and response.url.endswith("/api/v1/workspaces")
        )
    ) as workspace_creation:
        dialog.get_by_role("button", name="Create workspace", exact=True).click()

    created_workspace = get_api_object(workspace_creation.value.json())
    workspace_id = created_workspace.get("id")
    assert isinstance(workspace_id, str)

    expect(dialog).not_to_be_visible()
    expect_selected_workspace(page, name)
    expect(page).to_have_url(re.compile(f"/workspaces/{re.escape(workspace_id)}/databases$"))
    page.wait_for_function(
        "(workspaceId) => localStorage.getItem('selected_workspace_id') === workspaceId",
        arg=workspace_id,
    )


def expect_selected_workspace(page: Page, name: str) -> None:
    selected_workspace = page.get_by_role("combobox", name="Selected workspace")
    expect(selected_workspace).to_contain_text(name)


def create_local_storage(page: Page, name: str) -> None:
    page.get_by_role("link", name="Storages", exact=True).click()
    page.get_by_role("button", name="Add storage", exact=True).click()

    dialog = page.get_by_role("dialog", name="Add storage", exact=True)
    dialog.get_by_role("textbox", name="Name", exact=True).fill(name)
    dialog.get_by_role("button", name="Test connection", exact=True).click()
    dialog.get_by_role("button", name="Save", exact=True).click()

    expect(dialog).not_to_be_visible()
    expect(page.get_by_role("button", name=name, exact=True)).to_be_visible()


def read_api(page: Page, path: str) -> dict[str, object]:
    """Reads the API inside the page, so the session cookie never reaches Python and its failure output."""
    response: object = page.evaluate(
        """async (path) => {
            const response = await fetch(path);
            return { isOk: response.ok, status: response.status, body: await response.text() };
        }""",
        path,
    )
    assert isinstance(response, dict)
    assert isinstance(response.get("isOk"), bool)
    assert isinstance(response.get("status"), int)
    body = response.get("body")
    assert isinstance(body, str)
    assert response["isOk"], f"GET {path} answered {response['status']}"

    return get_api_object(json.loads(body))


def write_api(page: Page, method: str, path: str, body: dict[str, object]) -> None:
    """Writes through the API inside the page, so the session cookie never reaches Python."""
    response: object = page.evaluate(
        """async ({ method, path, body }) => {
            const response = await fetch(path, {
                method,
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(body),
            });
            return { isOk: response.ok, status: response.status };
        }""",
        {"method": method, "path": path, "body": body},
    )
    assert isinstance(response, dict)
    assert response.get("isOk") is True, f"{method} {path} answered {response.get('status')}"


def read_browser_storage(page: Page, key: str) -> str | None:
    value: object = page.evaluate("(key) => localStorage.getItem(key)", key)
    assert value is None or isinstance(value, str)
    return value
