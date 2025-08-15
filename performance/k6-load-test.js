// GridTelemetry k6 Load Testing Script
// This script provides comprehensive load testing for the GridTelemetry API
// It can be run locally during development or as part of CI/CD pipeline

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend, Counter } from 'k6/metrics';

// Custom metrics for detailed tracking
const errorRate = new Rate('error_rate');
const responseTime = new Trend('response_time');
const successCounter = new Counter('success_requests');
const errorCounter = new Counter('error_requests');

// Test configuration - can be overridden by environment variables
export const options = {
  // Default VUs and duration (can be overridden by env vars)
  vus: parseInt(__ENV.K6_VUS || '10'),
  duration: __ENV.K6_DURATION || '30s',

  // Performance thresholds - tests fail if these aren't met
  thresholds: {
    http_req_duration: [
      'p(95)<500',  // 95% of requests under 500ms
      'p(99)<1000', // 99% of requests under 1s
      'avg<200'     // Average response time under 200ms
    ],
    error_rate: ['rate<0.01'], // Error rate under 1%
    http_req_failed: ['rate<0.01'],
    success_requests: ['count>0'], // At least some successful requests
  },

  // Stages for ramping load (can be disabled with K6_SIMPLE=true)
  stages: __ENV.K6_SIMPLE ? undefined : [
    { duration: '10s', target: parseInt(__ENV.K6_VUS || '10') / 2 }, // Ramp up to 50% VUs
    { duration: '20s', target: parseInt(__ENV.K6_VUS || '10') },     // Stay at target VUs
    { duration: '10s', target: 0 },                                  // Ramp down
  ]
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8000';

// Test scenarios with weights - determines request distribution
const scenarios = [
  { name: 'health_check', weight: 20, exec: testHealthCheck },
  { name: 'api_health', weight: 15, exec: testApiHealth },
  { name: 'create_sensor', weight: 25, exec: testCreateSensor },
  { name: 'get_sensor', weight: 30, exec: testGetSensor },
  { name: 'list_sensors', weight: 10, exec: testListSensors },
];

// Store created sensor IDs for read operations
let sensorIds = [];

// Health endpoint test - should be very fast
export function testHealthCheck() {
  const response = http.get(`${BASE_URL}/health`);

  const success = check(response, {
    'health check status 200': (r) => r.status === 200,
    'health check response time < 100ms': (r) => r.timings.duration < 100,
    'health check has status': (r) => r.json('status') !== undefined,
  });

  updateMetrics(success, response);
}

// API health endpoint test
export function testApiHealth() {
  const response = http.get(`${BASE_URL}/api/v1/health`);

  const success = check(response, {
    'api health status 200': (r) => r.status === 200,
    'api health response time < 200ms': (r) => r.timings.duration < 200,
  });

  updateMetrics(success, response);
}

// Create sensor test - database write operation
export function testCreateSensor() {
  const sensorData = {
    name: `LoadTestSensor_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`,
    description: `Load test sensor created at ${new Date().toISOString()}`,
    type: ['TEMPERATURE', 'HUMIDITY', 'PRESSURE', 'GPS'][Math.floor(Math.random() * 4)],
    location: {
      latitude: (Math.random() - 0.5) * 180,  // -90 to 90
      longitude: (Math.random() - 0.5) * 360, // -180 to 180
      altitude: Math.random() * 1000
    },
    metadata: {
      test: 'k6-load-test',
      session: __ENV.K6_SESSION || 'default',
      created_by: 'k6'
    },
    owner_id: `load-test-user-${Math.floor(Math.random() * 10)}`
  };

  const response = http.post(
    `${BASE_URL}/api/v1/sensors`,
    JSON.stringify(sensorData),
    {
      headers: {
        'Content-Type': 'application/json',
        'User-Agent': 'k6-load-test'
      }
    }
  );

  const success = check(response, {
    'create sensor status 201': (r) => r.status === 201,
    'create sensor response time < 1000ms': (r) => r.timings.duration < 1000,
    'create sensor has id': (r) => r.json('id') !== null && r.json('id') !== '',
    'create sensor has version': (r) => r.json('version') === 1,
  });

  if (success && response.json('id')) {
    sensorIds.push(response.json('id'));
    // Keep only the last 100 sensor IDs to prevent memory issues
    if (sensorIds.length > 100) {
      sensorIds = sensorIds.slice(-100);
    }
  }

  updateMetrics(success, response);
}

// Get sensor test - database read operation
export function testGetSensor() {
  let sensorId;

  if (sensorIds.length === 0) {
    // If no sensors created yet, test with a dummy ID (should return 404)
    sensorId = 'non-existent-sensor-id';
  } else {
    // Pick a random sensor ID from our created sensors
    sensorId = sensorIds[Math.floor(Math.random() * sensorIds.length)];
  }

  const response = http.get(`${BASE_URL}/api/v1/sensors/${sensorId}`, {
    headers: { 'User-Agent': 'k6-load-test' }
  });

  let success;
  if (sensorIds.length === 0) {
    // Expect 404 for non-existent sensor
    success = check(response, {
      'get sensor handles missing sensor': (r) => r.status === 404,
      'get sensor response time < 300ms': (r) => r.timings.duration < 300,
    });
  } else {
    // Expect 200 for existing sensor
    success = check(response, {
      'get sensor status 200': (r) => r.status === 200,
      'get sensor response time < 300ms': (r) => r.timings.duration < 300,
      'get sensor has name': (r) => r.json('name') !== '',
      'get sensor has version': (r) => r.json('version') >= 1,
    });
  }

  updateMetrics(success, response);
}

// List sensors test - database query operation
export function testListSensors() {
  const params = {
    limit: Math.floor(Math.random() * 50) + 10, // 10-60 sensors
    offset: Math.floor(Math.random() * 20),     // 0-20 offset
  };

  const url = `${BASE_URL}/api/v1/sensors?limit=${params.limit}&offset=${params.offset}`;
  const response = http.get(url, {
    headers: { 'User-Agent': 'k6-load-test' }
  });

  const success = check(response, {
    'list sensors status 200': (r) => r.status === 200,
    'list sensors response time < 500ms': (r) => r.timings.duration < 500,
    'list sensors has array': (r) => Array.isArray(r.json('sensors')),
    'list sensors has pagination': (r) => r.json('total_count') !== undefined,
  });

  updateMetrics(success, response);
}

// Update custom metrics
function updateMetrics(success, response) {
  if (success) {
    successCounter.add(1);
  } else {
    errorCounter.add(1);
    errorRate.add(1);
  }
  responseTime.add(response.timings.duration);
}

// Main test function - randomly selects scenario based on weights
export default function() {
  // Calculate total weight
  const totalWeight = scenarios.reduce((sum, scenario) => sum + scenario.weight, 0);

  // Select scenario based on weight
  let random = Math.random() * totalWeight;
  let selectedScenario = scenarios[0]; // fallback

  for (const scenario of scenarios) {
    random -= scenario.weight;
    if (random <= 0) {
      selectedScenario = scenario;
      break;
    }
  }

  // Execute selected scenario
  selectedScenario.exec();

  // Random sleep between requests (0-2 seconds)
  sleep(Math.random() * 2);
}

// Custom summary function to format results
export function handleSummary(data) {
  const summary = {
    test_info: {
      started_at: data.state.testRunStart,
      ended_at: data.state.testRunEnd,
      duration_ms: data.state.testRunDurationMs,
      vus: data.options.vus,
      duration: data.options.duration,
    },
    metrics: {
      http_reqs: {
        total: data.metrics.http_reqs?.values?.count || 0,
        rate: data.metrics.http_reqs?.values?.rate || 0,
      },
      http_req_failed: {
        rate: data.metrics.http_req_failed?.values?.rate || 0,
        count: data.metrics.http_req_failed?.values?.fails || 0,
      },
      http_req_duration: {
        avg: data.metrics.http_req_duration?.values?.avg || 0,
        min: data.metrics.http_req_duration?.values?.min || 0,
        max: data.metrics.http_req_duration?.values?.max || 0,
        p95: data.metrics.http_req_duration?.values?.['p(95)'] || 0,
        p99: data.metrics.http_req_duration?.values?.['p(99)'] || 0,
      },
      success_requests: data.metrics.success_requests?.values?.count || 0,
      error_requests: data.metrics.error_requests?.values?.count || 0,
      data_received: data.metrics.data_received?.values?.count || 0,
      data_sent: data.metrics.data_sent?.values?.count || 0,
    }
  };

  return {
    'performance-results.json': JSON.stringify(summary, null, 2),
    'stdout': generateTextSummary(summary),
  };
}

// Generate human-readable text summary
function generateTextSummary(summary) {
  const metrics = summary.metrics;
  const successRate = ((metrics.success_requests / (metrics.success_requests + metrics.error_requests)) * 100).toFixed(2);

  return `
=== GridTelemetry Load Test Results ===

Test Configuration:
  Duration: ${(summary.test_info.duration_ms / 1000).toFixed(1)}s
  Virtual Users: ${summary.test_info.vus}

Request Statistics:
  Total Requests: ${metrics.http_reqs.total}
  Requests/sec: ${metrics.http_reqs.rate.toFixed(2)}
  Success Rate: ${successRate}%
  Failed Requests: ${metrics.http_req_failed.count} (${(metrics.http_req_failed.rate * 100).toFixed(2)}%)

Response Times:
  Average: ${metrics.http_req_duration.avg.toFixed(2)}ms
  Min: ${metrics.http_req_duration.min.toFixed(2)}ms
  Max: ${metrics.http_req_duration.max.toFixed(2)}ms
  95th percentile: ${metrics.http_req_duration.p95.toFixed(2)}ms
  99th percentile: ${metrics.http_req_duration.p99.toFixed(2)}ms

Data Transfer:
  Data Received: ${(metrics.data_received / 1024).toFixed(2)} KB
  Data Sent: ${(metrics.data_sent / 1024).toFixed(2)} KB

Performance Assessment:
  ${metrics.http_req_duration.p95 < 500 ? '✅' : '❌'} 95th percentile < 500ms
  ${metrics.http_req_duration.avg < 200 ? '✅' : '❌'} Average response time < 200ms
  ${metrics.http_req_failed.rate < 0.01 ? '✅' : '❌'} Error rate < 1%
  ${successRate >= 99 ? '✅' : '❌'} Success rate ≥ 99%
`;
}
