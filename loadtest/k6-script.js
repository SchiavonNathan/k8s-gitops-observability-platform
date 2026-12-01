import http from "k6/http";
import { check, sleep } from "k6";

export const options = {
  stages: [
    { duration: "20s", target: 15 }, // Ramp up to 15 virtual users
    { duration: "60s", target: 40 }, // Sustain load to trigger CPU HPA scaling
    { duration: "20s", target: 0 },  // Ramp down
  ],
  thresholds: {
    http_req_failed: ["rate<0.05"],    // SLO: < 5% errors
    http_req_duration: ["p(95)<500"],  // SLO: p95 latency < 500ms
  },
};

const BASE_URL = __ENV.BASE_URL || "http://127.0.0.1:8080";

export default function () {
  const payload = JSON.stringify({
    item: "cloud-native-book",
    amount: 79.9,
  });

  const params = {
    headers: {
      "Content-Type": "application/json",
      Host: "orders.local",
    },
  };

  const res = http.post(`${BASE_URL}/orders`, payload, params);
  check(res, {
    "status is 201": (r) => r.status === 201,
    "payment approved": (r) => r.body && r.body.includes("approved"),
  });

  sleep(0.2);
}
