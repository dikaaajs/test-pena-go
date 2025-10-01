import http from "k6/http";
import { check, sleep } from "k6";

export const options = {
  stages: [
    // Ramp-up to 1000 requests/second over 30 seconds
    { duration: "30s", target: 1000 },
  ],
  thresholds: {
    http_req_failed: ["rate<0.01"], // HTTP error rate less than 1%
    http_req_duration: ["p(95)<500"], // 95% of requests below 500ms
  },
};

// Generate random order data - versi pendek

function generateOrderData() {
  const randomProduct = `prod-${Math.floor(Math.random() * 3) + 1}`;

  return JSON.stringify({
    productId: randomProduct,
    qty: Math.floor(Math.random() * 5) + 1,
  });
}

export default function () {
  const url = "http://localhost:8080/orders";

  const payload = generateOrderData();

  const params = {
    headers: {
      "Content-Type": "application/json",
    },
    tags: {
      name: "create_order",
    },
  };

  const response = http.post(url, payload, params);

  // Check if request was successful
  check(response, {
    "status is 201": (r) => r.status === 201,
    "response time < 500ms": (r) => r.timings.duration < 500,
    "has order ID": (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.id !== undefined;
      } catch (e) {
        return false;
      }
    },
  });

  // Small sleep between requests (1 second / 1000 requests = 1ms)
  sleep(0.001);
}
