import http from 'k6/http';
import { check, sleep } from 'k6';

// 1. 配置压测场景：直接冲击 3000 并发
export const options = {
  scenarios: {
    history_load_test: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '30s', target: 500 },   // 快速预热
        { duration: '1m', target: 3000 },   // 拉升到 3000 并发 (此时应该能看到 gopool 发挥作用)
        { duration: '30s', target: 0 },     // 结束
      ],
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.05'], // 允许 5% 的失败率（高并发下可能会有丢包）
    http_req_duration: ['p(95)<500'], 
  },
};

const BASE_URL = 'http://localhost:9922/v1/api';

// ⚠️⚠️⚠️ 请在这里填入你之前成功登录后获取的 Token ⚠️⚠️⚠️
// 这里的 Token 只要是有效的就行，所有虚拟用户共用一个 Token 在压测后端性能时是完全可以的
// 甚至为了方便，你可以去数据库把某个用户的 token 过期时间改得非常长，或者临时改一下代码让 token 不过期
// const HARDCODED_TOKEN = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJ1c2VyX3V1aWQiOiJ1c2VyXzAiLCJ1c2VyX25hbWUiOiJ1c2VyXzAiLCJyb2xlIjoidXNlciIsImlzcyI6ImdvLWJhc2ljLWFyY2giLCJleHAiOjE3NjU1NDU2MDB9.你的Token签名部分...";
const HARDCODED_TOKEN = "eeyJ1c2VyX2lkIjoxLCJ1c2VyX3V1aWQiOiI1NTViY2Y0Ni0zZjQyLTRlYTEtYWJjMS04MjNlNzA3ZDg3ZGUiLCJ1c2VyX25hciIsImlzcyI6Imxpb25jaGF0IiwiZXhwIjoxNzY2MTU2MjIxfQ.giHBYbx-rkqJf06YI2wICc_1AUY_jzl_oU3MhU6ODe4";



export default function () {
  
  const authHeaders = {
    'Content-Type': 'application/json',
    'Authorization': `Bearer ${HARDCODED_TOKEN}`,
  };

  // --- 核心业务压测 (听歌上报) ---
  // 随机歌曲 ID
  const randomSongId = Math.floor(Math.random() * 1000) + 1;
  
  const historyPayload = JSON.stringify({
    song_id: randomSongId,
    progress: 120,
    duration: 300,
    platform: "web",
  });

  // 1. 发送上报请求 (这是此次测试的重点：Gopool + Kafka)
  const historyRes = http.post(`${BASE_URL}/history/add`, historyPayload, { headers: authHeaders });

  check(historyRes, {
    'history status 200': (r) => r.status === 200,
  });

  // 极短的间隔，让并发压力更密集
  sleep(Math.random() * 1); 
}