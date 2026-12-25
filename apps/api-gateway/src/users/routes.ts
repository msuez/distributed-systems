import { Router } from 'express';
import type { Dependencies } from '../app.ts';
import { authenticate } from '../auth/authenticate.ts';
import { getUser } from './get.ts';
import { listUsers } from './list.ts';
import { me } from './me.ts';

// /me comes before /:id, or it would be taken for an id.
export const userRoutes = (dependencies: Dependencies) =>
  Router()
    .get('/', listUsers(dependencies))
    .get('/me', authenticate(dependencies.jwks), me(dependencies))
    .get('/:id', getUser(dependencies));
