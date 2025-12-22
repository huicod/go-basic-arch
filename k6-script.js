import http from 'k6/http';
import { check, sleep } from 'k6';

// 1. 配置压测场景
export const options = {
  scenarios: {
    history_load_test: {
      executor: 'ramping-vus', // 阶梯式施压
      startVUs: 0,
      stages: [
        { duration: '30s', target: 50 },  // 预热：30秒升至50人
        { duration: '1m', target: 200 },  // 爬坡：1分钟升至200人
        { duration: '2m', target: 500 },  // 洪峰：2分钟保持500人在线 (测试重点)
        { duration: '30s', target: 0 },   // 结束
      ],
    },
  },
  thresholds: {
    // 成功率需 > 95%
    http_req_failed: ['rate<0.05'], 
    // 95% 的请求需在 800ms 内返回 (含登录耗时，所以放宽一点)
    http_req_duration: ['p(95)<800'], 
  },
};

// const BASE_URL = 'http://localhost:9922/v1/api';
const BASE_URL = 'http://host.docker.internal:9922/v1/api';

export default function () {
  // --- 步骤 A: 随机身份登录 ---
  
  // 1. 随机挑选一个 ID (对应 seed 脚本生成的 0 ~ 9999)
  const randomUserId = Math.floor(Math.random() * 10000);
  const account = `user_${randomUserId}`; 
  
  // 2. 构造登录请求
  const loginPayload = JSON.stringify({
    account: account,     // 动态账号
    password: "123456",   // 统一密码
  });

  const headers = { 'Content-Type': 'application/json' };

  // 发送登录
  const loginRes = http.post(`${BASE_URL}/user/login`, loginPayload, { headers: headers });

  // 3. 校验登录是否成功
  // 注意：如果随机到某账号不存在(极低概率)或者数据库锁死，这里会失败
  const isLoginSuccess = check(loginRes, {
    'login success': (r) => r.status === 200,
    'has token': (r) => r.json('access_token') !== undefined,
  });

  if (!isLoginSuccess) {
    // 登录失败则记录日志并退出本次迭代，不计入后续业务错误
    // console.error(`Login failed for ${account}: ${loginRes.status}`);
    return;
  }

  const token = loginRes.json('access_token');
  const authHeaders = {
    'Content-Type': 'application/json',
    'Authorization': `Bearer ${token}`,
  };

  // --- 步骤 B: 听歌上报 (核心业务) ---

  // 1. 随机听一首歌 (ID 1 ~ 1000)
  const randomSongId = Math.floor(Math.random() * 1000) + 1;
  
  const historyPayload = JSON.stringify({
    song_id: randomSongId,
    progress: 120, // 假装听了2分钟
    duration: 300,
    platform: "web",
  });

  // 发送上报请求
  const historyRes = http.post(`${BASE_URL}/history/add`, historyPayload, { headers: authHeaders });

  check(historyRes, {
    'history add 200': (r) => r.status === 200,
  });

  // --- 步骤 C: (可选) 读取歌曲详情，测试 Redis ---
  const detailRes = http.get(`${BASE_URL}/song/detail?id=${randomSongId}`, { headers: authHeaders });
  
  check(detailRes, {
    'song detail 200': (r) => r.status === 200,
  });

  // 模拟用户听完一首歌后的随机间隔 (1~3秒)
  sleep(Math.random() * 2 + 1);
}