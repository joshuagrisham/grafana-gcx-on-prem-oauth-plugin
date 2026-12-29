import React from 'react';
import { of, throwError } from 'rxjs';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import AuthorizePage from './AuthorizePage';

const fetchMock = jest.fn();

jest.mock('@grafana/runtime', () => ({
  PluginPage: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
  config: { bootData: { user: { login: 'alice', orgName: 'Main Org.' } } },
  getBackendSrv: () => ({ fetch: fetchMock }),
  isFetchError: (e: unknown) => typeof e === 'object' && e !== null && 'status' in e && 'data' in e,
}));

const open = (query: string) => {
  window.history.pushState({}, '', `/authorize?${query}`);
  return render(<AuthorizePage />);
};

describe('AuthorizePage', () => {
  let submit: jest.SpyInstance;

  beforeEach(() => {
    fetchMock.mockReset();
    submit = jest.spyOn(HTMLFormElement.prototype, 'submit').mockImplementation(() => {});
    jest.spyOn(console, 'error').mockImplementation(() => {});
  });
  afterEach(() => jest.restoreAllMocks());

  test('does not create a token until the user approves', async () => {
    fetchMock.mockReturnValue(of({ data: { key: 'glsa_test' } }));
    const { container } = open('state=abc&callback_port=4567&name=my-cli');

    expect(screen.getByText('my-cli')).toBeInTheDocument();
    expect(screen.getByText('alice')).toBeInTheDocument();
    expect(fetchMock).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole('button', { name: 'Approve' }));
    await waitFor(() => expect(submit).toHaveBeenCalledTimes(1));

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock.mock.calls[0][0].data).toEqual({ name: 'my-cli' });
    const form = container.querySelector('form');
    expect(form).toHaveAttribute('action', 'http://127.0.0.1:4567/callback');
    expect(form?.querySelector('[name=state]')).toHaveValue('abc');
    expect(form?.querySelector('[name=token]')).toHaveValue('glsa_test');
  });

  test('cancelling creates no token', () => {
    open('state=abc&callback_port=4567');
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
    expect(screen.getByText('Sign-in cancelled')).toBeInTheDocument();
    expect(fetchMock).not.toHaveBeenCalled();
  });

  test('shows the backend error', async () => {
    fetchMock.mockReturnValue(throwError(() => ({ status: 429, data: { error: 'token limit reached' } })));
    open('state=abc&callback_port=4567');
    fireEvent.click(screen.getByRole('button', { name: 'Approve' }));
    expect(await screen.findByText('token limit reached')).toBeInTheDocument();
    expect(submit).not.toHaveBeenCalled();
  });

  test.each(['callback_port=4567', 'state=abc', 'state=abc&callback_port=70000'])('rejects %s', (query) => {
    open(query);
    expect(screen.getByText('Sign-in failed')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Approve' })).not.toBeInTheDocument();
  });
});
