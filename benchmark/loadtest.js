import http from 'k6/http'
import { check, sleep } from 'k6'

export let options = {
  vus: 1000,
  duration: '30s',
  thresholds: {
    http_req_duration: ['p(95)<10'],
    http_req_failed: ['rate<0.01']
  }
}

export default () => {
  const payload = JSON.stringify({ original_url: 'https://example.com', custom_alias: '' })
  const params = {
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${__ENV.AUTH_TOKEN}`
    }
  }

  const res = http.post('http://localhost:8080/api/url/shorten', payload, params)
  check(res, {
    'shorten returned 2xx': (r) => r.status >= 200 && r.status < 300
  })
  sleep(0.1)
}
