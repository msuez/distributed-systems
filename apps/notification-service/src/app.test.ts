import request from 'supertest';
import { describe, it } from 'vitest';
import { createApp } from './app.ts';

const up = async () => {};
const down = async () => {
  throw new Error('MySQL is down');
};

describe('health', () => {
  it('is alive and ready while MySQL answers', async () => {
    const app = createApp(up);
    await request(app).get('/healthz').expect(200);
    await request(app).get('/readyz').expect(200);
  });

  it('stays alive but is not ready while MySQL does not', async () => {
    const app = createApp(down);
    await request(app).get('/healthz').expect(200);
    await request(app).get('/readyz').expect(503);
  });

  it('serves nothing else', async () => {
    await request(createApp(up)).get('/contacts').expect(404);
  });
});
