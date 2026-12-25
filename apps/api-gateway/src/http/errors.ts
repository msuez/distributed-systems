import type { ErrorRequestHandler, RequestHandler, Response } from 'express';
import type { Logger } from 'pino';
import { notFound, type Problem, toProblem } from './problem.ts';

const send = (res: Response, problem: Problem) => {
  if (problem.status === 401) res.set('WWW-Authenticate', 'Bearer');
  res.status(problem.status).type('application/problem+json').send(JSON.stringify(problem));
};

export const handleNotFound: RequestHandler = (_req, res) => {
  send(res, notFound);
};

export const handleErrors =
  (logger: Logger): ErrorRequestHandler =>
  (error, _req, res, _next) => {
    const problem = toProblem(error);
    if (problem.status >= 500) logger.error({ err: error }, 'request failed');
    send(res, problem);
  };
