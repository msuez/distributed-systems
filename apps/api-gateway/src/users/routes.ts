import { Router } from 'express';
import type { Dependencies } from '../app.ts';
import { authenticate } from '../auth/authenticate.ts';
import { me } from './me.ts';

export const userRoutes = (dependencies: Dependencies) =>
  Router().get('/me', authenticate(dependencies.jwks), me(dependencies));
