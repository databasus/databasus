import { useEffectEvent, useLayoutEffect, useRef, useState } from 'react';

import {
  type DatabaseSettingsTarget,
  type DatabaseTestResult,
  databaseApi,
} from '@/entities/databases';
import { useSessionMutation } from '@/shared/api';
import { getSessionSnapshot, isCurrentSession, subscribeSession } from '@/shared/auth';
import { RequestRevision } from '@/shared/lib/RequestRevision';

export type DatabaseConnectionTestFailure =
  | { kind: 'result'; result: DatabaseTestResult }
  | { kind: 'api'; error: unknown };

// A superseded test was overtaken by changed settings, another session or a test already running,
// so its answer says nothing about the current settings.
export type DatabaseConnectionTestOutcome =
  | { kind: 'passed' }
  | { kind: 'failed'; failure: DatabaseConnectionTestFailure }
  | { kind: 'superseded' };

interface Options<Change> {
  onChange: (change: Change) => void;
  onTestSucceeded: (target: DatabaseSettingsTarget) => void;
}

export function useDatabaseConnectionTest<Change>(options: Options<Change>) {
  const testDatabaseSettingsMutation = useSessionMutation({
    mutationFn: (parameters: Parameters<typeof databaseApi.testDatabaseSettings>) =>
      databaseApi.testDatabaseSettings(...parameters),
  });
  const { reset: resetRequest } = testDatabaseSettingsMutation;

  const isTesting = testDatabaseSettingsMutation.isPending;
  const [isTested, setIsTested] = useState(false);
  const [failure, setFailure] = useState<DatabaseConnectionTestFailure>();

  const withdrawTest = () => {
    revisions.current.test.Invalidate();
    isTestActive.current = false;
    resetRequest();
    setIsTested(false);
    setFailure(undefined);
  };

  const changeConnection = (change: Change) => {
    revisions.current.settings.Invalidate();
    withdrawTest();
    callbacks.current.onChange(change);
  };

  // For a setting such as a schema or table selection, which a test does not depend on.
  const changeNonConnection = (change: Change) => {
    callbacks.current.onChange(change);
  };

  const testConnection = async (
    target: DatabaseSettingsTarget,
  ): Promise<DatabaseConnectionTestOutcome> => {
    if (isTestActive.current) return { kind: 'superseded' };

    const session = getSessionSnapshot();
    const contextRevision = revisions.current.context.GetCurrent();
    const settingsRevision = revisions.current.settings.GetCurrent();
    const testRevision = revisions.current.test.Invalidate();
    const isCurrent = () =>
      isCurrentSession(session) &&
      revisions.current.context.IsCurrent(contextRevision) &&
      revisions.current.settings.IsCurrent(settingsRevision) &&
      revisions.current.test.IsCurrent(testRevision);

    isTestActive.current = true;

    setFailure(undefined);

    try {
      const testResult = await testDatabaseSettingsMutation.mutateAsync([target]);
      if (!isCurrent()) return { kind: 'superseded' };

      if (testResult.isConnected) {
        setIsTested(true);
        callbacks.current.onTestSucceeded(target);

        return { kind: 'passed' };
      }

      const failure: DatabaseConnectionTestFailure = { kind: 'result', result: testResult };
      setIsTested(false);
      setFailure(failure);

      return { kind: 'failed', failure };
    } catch (e) {
      if (!isCurrent()) return { kind: 'superseded' };

      const failure: DatabaseConnectionTestFailure = { kind: 'api', error: e };
      setIsTested(false);
      setFailure(failure);

      return { kind: 'failed', failure };
    } finally {
      if (revisions.current.test.IsCurrent(testRevision)) {
        isTestActive.current = false;
        resetRequest();
      }
    }
  };

  const revisions = useRef({
    context: new RequestRevision(),
    settings: new RequestRevision(),
    test: new RequestRevision(),
  });
  const isTestActive = useRef(false);
  const callbacks = useRef(options);

  useLayoutEffect(() => {
    callbacks.current = options;
  });

  const withdrawSessionTest = useEffectEvent(withdrawTest);

  useLayoutEffect(() => {
    const { context: contextRevision, test: testRevision } = revisions.current;
    const cancelForNewSession = () => {
      contextRevision.Invalidate();
      withdrawSessionTest();
    };
    const unsubscribe = subscribeSession(cancelForNewSession);

    return () => {
      unsubscribe();
      contextRevision.Invalidate();
      testRevision.Invalidate();
      isTestActive.current = false;
    };
  }, []);

  return { isTesting, isTested, failure, testConnection, changeConnection, changeNonConnection };
}
