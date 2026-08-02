import http from 'k6/http';
import { check, sleep } from 'k6';

const baseURL = __ENV.BASE_URL || 'http://127.0.0.1:8080';
const targetRPS = Number(__ENV.TARGET_RPS || 10);
const duration = __ENV.DURATION || '5m';

export const options = {
  scenarios: {
    public_reads: {
      executor: 'constant-arrival-rate',
      rate: targetRPS,
      timeUnit: '1s',
      duration,
      preAllocatedVUs: Math.max(10, targetRPS),
      maxVUs: Math.max(50, targetRPS * 4),
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.001'],
    'http_req_duration{route:public-search}': ['p(95)<200', 'p(99)<500'],
  },
};

export default function () {
  const response = http.get(`${baseURL}/v1/public/search/listings?page_size=20`, {
    tags: { route: 'public-search' },
    headers: { 'X-Request-ID': `k6-${__VU}-${__ITER}` },
  });
  check(response, {
    'search is 200': (result) => result.status === 200,
    'request id returned': (result) => Boolean(result.headers['X-Request-Id']),
    'rate policy returned': (result) => Boolean(result.headers['Ratelimit-Policy'] || result.headers['RateLimit-Policy']),
  });
  sleep(0.05);
}
