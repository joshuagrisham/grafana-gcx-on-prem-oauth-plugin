import { createServer } from 'node:http';
import type { AddressInfo } from 'node:net';
import { expect, test } from './fixtures';
import { ROUTES } from '../src/constants';

test('approving a sign-in posts a working token to the client', async ({ gotoPage, page, request, baseURL }) => {
  let received: (form: URLSearchParams) => void;
  const callback = new Promise<URLSearchParams>((resolve) => (received = resolve));
  const server = createServer((req, res) => {
    let body = '';
    req.on('data', (chunk) => (body += chunk));
    req.on('end', () => {
      res.end('signed in');
      if (req.method === 'POST') {
        received(new URLSearchParams(body));
      }
    });
  });
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));

  try {
    const { port } = server.address() as AddressInfo;
    await gotoPage(`/${ROUTES.Authorize}?state=e2e-state&callback_port=${port}&name=e2e-${Date.now()}&secondsToLive=300`);
    await page.getByRole('button', { name: 'Approve' }).click();

    const form = await callback;
    expect(form.get('state')).toBe('e2e-state');
    await expect(page.getByText('signed in')).toBeVisible();

    const org = await request.get(`${baseURL}/api/org`, {
      headers: { Authorization: `Bearer ${form.get('token')}`, Cookie: '' },
    });
    expect(org.status()).toBe(200);
  } finally {
    server.close();
  }
});
