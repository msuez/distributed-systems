import { Router } from 'express';
import type { Dependencies } from '../app.ts';
import { signin } from './signin.ts';
import { signup } from './signup.ts';

export const authRoutes = (dependencies: Dependencies) =>
  Router().post('/signup', signup(dependencies)).post('/signin', signin(dependencies));
