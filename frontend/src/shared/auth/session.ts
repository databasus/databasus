export interface SessionSnapshot {
  readonly userId: string | undefined;
  readonly generation: number;
}

// SignedInIdentity is what a completed sign-in tells the interface; the session itself travels in
// the cookie the browser keeps.
export interface SignedInIdentity {
  readonly userId: string;
}

export interface AuthIntent {
  readonly generation: number;
  readonly revision: number;
}

// The browser keeps the session in an HttpOnly cookie. Browsers that ran a bearer-token build may
// still hold that token under this key, so the first read of the session and every transition
// remove it.
const LEGACY_TOKEN_KEY = 'databasus_user_token';
const USER_KEY = 'databasus_user_id';
const SCOPED_SELECTION_KEY = /^selected[A-Z][A-Za-z]*Id_/;
const listeners = new Set<() => void>();
let snapshot: SessionSnapshot = { userId: undefined, generation: 0 };
let intentRevision = 0;
let isLegacyTokenRemoved = false;

export const getSessionSnapshot = (): SessionSnapshot => {
  if (!isLegacyTokenRemoved) {
    globalThis.localStorage?.removeItem(LEGACY_TOKEN_KEY);
    isLegacyTokenRemoved = true;
  }

  const userId = globalThis.localStorage?.getItem(USER_KEY) || undefined;
  if (userId !== snapshot.userId) {
    snapshot = { userId, generation: snapshot.generation + 1 };
    intentRevision++;
  }
  return snapshot;
};

export const subscribeSession = (listener: () => void): (() => void) => {
  listeners.add(listener);
  let isSubscribed = true;
  return () => {
    if (!isSubscribed) return;
    isSubscribed = false;
    listeners.delete(listener);
  };
};

export const isCurrentSession = (session: SessionSnapshot): boolean =>
  session === getSessionSnapshot();

const removeScopedSelections = () => {
  const storage = globalThis.localStorage;
  if (!storage) return;

  const storedKeys = Array.from({ length: storage.length }, (_, index) => storage.key(index));
  for (const storedKey of storedKeys)
    if (storedKey && SCOPED_SELECTION_KEY.test(storedKey)) storage.removeItem(storedKey);
};

const publishSession = (identity?: SignedInIdentity) => {
  const generation = getSessionSnapshot().generation + 1;
  globalThis.localStorage?.removeItem(LEGACY_TOKEN_KEY);
  if (identity) globalThis.localStorage?.setItem(USER_KEY, identity.userId);
  else globalThis.localStorage?.removeItem(USER_KEY);

  globalThis.localStorage?.removeItem('selected_workspace_id');
  removeScopedSelections();
  globalThis.localStorage?.removeItem('logicalBackupListFilter');
  globalThis.localStorage?.removeItem('physicalBackupsFilters');
  globalThis.sessionStorage?.removeItem('databasus_oauth_sign_in_attempt');

  snapshot = { userId: identity?.userId, generation };
  intentRevision++;
  for (const listener of listeners) listener();
};

export const activateSession = (identity: SignedInIdentity) => publishSession(identity);

export const invalidateSession = (session = getSessionSnapshot()): boolean => {
  if (!session.userId || !isCurrentSession(session)) return false;
  publishSession();
  return true;
};

export const getAuthIntent = (): AuthIntent => ({
  generation: getSessionSnapshot().generation,
  revision: intentRevision,
});
export const beginAuthIntent = (): AuthIntent => {
  globalThis.sessionStorage?.removeItem('databasus_oauth_sign_in_attempt');
  intentRevision++;

  return getAuthIntent();
};
export const isCurrentAuthIntent = (intent: AuthIntent): boolean =>
  intent.generation === getSessionSnapshot().generation && intent.revision === intentRevision;
export const abandonAuthIntent = (intent: AuthIntent): void => {
  if (isCurrentAuthIntent(intent)) {
    globalThis.sessionStorage?.removeItem('databasus_oauth_sign_in_attempt');
    intentRevision++;
  }
};
export const acceptAuthSession = ({
  intent,
  session,
}: {
  intent: AuthIntent;
  session: SignedInIdentity;
}): boolean => {
  if (!isCurrentAuthIntent(intent)) return false;
  activateSession(session);
  return true;
};
