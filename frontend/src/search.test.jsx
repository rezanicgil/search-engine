import { afterEach, beforeEach, expect, test, vi } from 'vitest';
import { cleanup, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import App from './App';
import api from './services/api';
import { store } from './store/store';
import { resetSearch } from './store/slices/searchSlice';

// The whole client runs here. Only the network is replaced, below the API layer.
let searches;
let answer;

const page = (titles, more = {}) => ({
  results: titles.map((title, id) => ({ id, title, type: 'article', score: 1, published_at: '2026-12-01T00:00:00Z' })),
  total: titles.length,
  page: 1,
  per_page: 10,
  total_pages: 1,
  ...more,
});
const title = (name) => screen.findByRole('heading', { name }, { timeout: 2000 });
const box = () => screen.getByRole('textbox', { name: 'Search' });

beforeEach(() => {
  searches = [];
  answer = ({ query }) => page(query ? [`Found ${query}`] : ['Everything']);
  window.scrollTo = vi.fn();
  vi.spyOn(console, 'error').mockImplementation(() => {});
  api.defaults.adapter = async (config) => {
    let data = config.url === '/stats' ? null : [];
    if (config.url === '/search') {
      searches.push(config.params);
      data = await answer(config.params);
    }
    return { data: { data }, status: 200, statusText: 'OK', headers: {}, config };
  };
  store.dispatch(resetSearch());
});
afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

test('typing searches once, after the visitor stops', async () => {
  render(<App />);
  await title('Everything');
  await userEvent.type(box(), 'C++ basics');
  await title('Found C++ basics');
  expect(searches.map((params) => params.query)).toEqual([undefined, 'C++ basics']);
});

test('clearing the box shows everything again', async () => {
  render(<App />);
  await userEvent.type(box(), 'go{Enter}');
  await title('Found go');
  await userEvent.clear(box());
  await title('Everything');
});

test('a slow answer to an old search does not replace the new one', async () => {
  render(<App />);
  let answerOld;
  answer = ({ query }) => {
    if (query === 'old') return new Promise((resolve) => (answerOld = () => resolve(page(['Old']))));
    return page([query === 'new' ? 'New' : 'Everything']);
  };
  await title('Everything');
  await userEvent.type(box(), 'old{Enter}');
  await waitFor(() => expect(answerOld).toBeDefined());
  await userEvent.clear(box());
  await userEvent.type(box(), 'new{Enter}');
  await title('New');
  answerOld();
  await new Promise((resolve) => setTimeout(resolve, 50));
  expect(screen.queryByRole('heading', { name: 'Old' })).toBeNull();
  expect(screen.getByRole('heading', { name: 'New' })).toBeDefined();
});

test('a new filter goes back to the first page', async () => {
  answer = ({ page: number }) => page([`Page ${number}`], { page: number, total: 20, total_pages: 2 });
  render(<App />);
  await title('Page 1');
  await userEvent.click(screen.getByRole('button', { name: 'Next' }));
  await title('Page 2');
  await userEvent.selectOptions(screen.getByLabelText('Content Type'), 'video');
  await title('Page 1');
  expect(searches.at(-1)).toMatchObject({ type: 'video', page: 1 });
});

test('a failed search shows what the server said', async () => {
  render(<App />);
  await title('Everything');
  answer = () => {
    throw Object.assign(new Error('Request failed'), {
      response: { data: { error: { code: 'DATABASE_ERROR', message: 'The search failed' } } },
    });
  };
  await userEvent.type(box(), 'go{Enter}');
  await screen.findByText('The search failed');
});
