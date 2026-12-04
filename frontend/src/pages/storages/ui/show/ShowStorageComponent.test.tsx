// @vitest-environment happy-dom
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { ShowStorageComponent } from '@/pages/storages/ui/show/ShowStorageComponent';
import { renderScreen } from '@/shared/lib/test/renderScreen';

describe('ShowStorageComponent', () => {
  it('shows the sub-path of a local storage that has one', () => {
    renderScreen(
      <ShowStorageComponent
        storage={{
          id: 'storage-id',
          workspaceId: 'workspace-id',
          name: 'Team A',
          settings: { type: 'LOCAL', subPath: 'team-a' },
        }}
      />,
    );

    expect(screen.getByText('Sub-path')).toBeTruthy();
    expect(screen.getByText('team-a')).toBeTruthy();
  });

  it('shows no sub-path row for a local storage without one', () => {
    renderScreen(
      <ShowStorageComponent
        storage={{
          id: 'storage-id',
          workspaceId: 'workspace-id',
          name: 'Local',
          settings: { type: 'LOCAL' },
        }}
      />,
    );

    expect(screen.queryByText('Sub-path')).toBeNull();
  });
});
