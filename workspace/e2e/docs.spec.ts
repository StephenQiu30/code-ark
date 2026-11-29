import { test, expect } from '@playwright/test';

test('opens the Code Ark knowledge base from the home page', async ({
  page,
}) => {
  await page.goto('/');
  await expect(page.getByRole('heading', { level: 1 })).toHaveText(
    'Code Ark 知识库',
  );
  await page.getByRole('link', { name: '进入文档中心' }).click();
  await expect(page).toHaveURL(/\/docs$/);
  await expect(page.locator('article')).toContainText('从这里开始');
});

test('opens a design doc, its GitHub source, Markdown and search result', async ({
  page,
}) => {
  await page.goto('/docs');
  await page.locator('article').getByRole('link', { name: 'Design01' }).click();

  const path = '/docs/design/01-CodeArk工作箱顶层架构与蓝图同步设计';
  await expect(page).toHaveURL((url) => decodeURI(url.pathname) === path);
  await expect(page.locator('article')).toContainText('Code Ark');
  await page.getByRole('button', { name: 'Open', exact: true }).click();
  await expect(
    page.getByRole('link', { name: 'Open in GitHub' }),
  ).toHaveAttribute(
    'href',
    'https://github.com/StephenQiu30/code-ark/blob/main/workspace/content/' +
      encodeURI('design/01-CodeArk工作箱顶层架构与蓝图同步设计.md'),
  );
  await expect(
    page.getByRole('link', { name: 'View as Markdown' }),
  ).toHaveAttribute('href', encodeURI(path + '.md'));

  const markdown = await page.request.get(path + '.md');
  expect(markdown.ok()).toBe(true);
  expect(await markdown.text()).toContain('Code Ark');

  const search = await page.request.get('/api/search', {
    params: { query: '顶层架构' },
  });
  expect(search.ok()).toBe(true);
  const results: { url: string }[] = await search.json();
  expect(
    results.some((result) => decodeURI(result.url).split('#')[0] === path),
  ).toBe(true);
});

test('serves llms.txt and llms-full.txt', async ({ request }) => {
  const indexRes = await request.get('/llms.txt');
  expect(indexRes.ok()).toBe(true);
  expect(await indexRes.text()).toContain('/docs/');

  const fullRes = await request.get('/llms-full.txt');
  expect(fullRes.ok()).toBe(true);
  expect(await fullRes.text()).toContain('Code Ark');
});
