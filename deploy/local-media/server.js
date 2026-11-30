// 本地测试用媒体服务器（无需 Docker，替代 SRS）
// 启动：npm install && npm start
// 推流：rtmp://127.0.0.1:1935/live/{streamKey}
// 播放：http://127.0.0.1:8888/live/{streamKey}/index.m3u8
// 说明：HLS 转封装由 ffmpeg 完成，可用 FFMPEG_PATH 指定 ffmpeg 可执行文件路径
const NodeMediaServer = require('node-media-server');

const config = {
  rtmp: {
    port: 1935,
    chunk_size: 60000,
    gop_cache: true,
    ping: 30,
    ping_timeout: 60
  },
  http: {
    port: 8888,
    allow_origin: '*',
    mediaroot: './media'
  },
  trans: {
    ffmpeg: process.env.FFMPEG_PATH || 'ffmpeg',
    tasks: [
      {
        app: 'live',
        hls: true,
        hlsFlags: '[hls_time=2:hls_list_size=5:hls_flags=delete_segments]'
      }
    ]
  }
};

new NodeMediaServer(config).run();
