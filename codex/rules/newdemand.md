系统与认证模块
状态,HTTP 方法,路由 (Path),功能描述,备注
✅,POST,/admin/login/status,后台管理员登录验证,返回 Token
✅,POST,/user/login/status,用户名密码登录,返回 Token & UserInfo
✅,POST,/user/email/status,邮箱登录,
✅,POST,/user/add,用户注册,
⬜,POST,/user/sendVerificationCode,发送验证码,注册/忘记密码用
⬜,POST,/user/resetPassword,密码恢复,忘记密码
⬜,POST,/auth/refresh_token,刷新 Token,(可选) 长效登录机制

用户管理模块
状态,HTTP 方法,路由 (Path),功能描述,备注
✅,GET,/user,获取所有用户列表,管理员用，支持分页
✅,GET,/user/detail,获取指定ID的用户信息,
✅,DELETE,/user/delete,删除用户,管理员用，逻辑删除
✅,POST,/user/update,更新用户信息,昵称、签名、性别等
✅,POST,/user/updatePassword,更新用户密码,
✅,POST,/user/avatar/update,更新用户头像,上传文件

歌手模块
状态,HTTP 方法,路由 (Path),功能描述,备注
✅,POST,/singer/add,添加歌手,管理员用
✅,DELETE,/singer/delete,删除歌手,管理员用
✅,GET,/singer,获取所有歌手,支持分页
✅,POST,/singer/update,更新歌手信息,
✅,POST,/singer/avatar/update,更新歌手头像,
✅,GET,/singer/name/detail,根据歌手名查找歌手,模糊搜索
✅,GET,/singer/sex/detail,根据歌手性别查找歌手,分类筛选

歌曲模块
状态,HTTP 方法,路由 (Path),功能描述,备注
✅,POST,/song/add,添加歌曲,同时上传歌词和歌曲文件
✅,DELETE,/song/delete,删除歌曲,
✅,GET,/song,获取所有歌曲,支持分页
✅,GET,/song/detail,获取指定歌曲ID的信息,需关联查询 SongStat
✅,GET,/song/singer/detail,获取指定歌手ID的歌曲列表,
✅,GET,/song/singerName/detail,根据歌手名模糊查询歌曲,
✅,POST,/song/update,更新歌曲信息,
✅,POST,/song/img/update,更新歌曲图片,
✅,POST,/song/url/update,更新歌曲文件,MP3/FLAC 等
✅,POST,/song/lrc/update,更新歌曲的歌词文件,
✅,GET,/song/stat,获取歌曲统计数据,(新) 独立查询播放/收藏数，优化性能

歌单模块
状态,HTTP 方法,路由 (Path),功能描述,备注
✅,POST,/songList/add,添加歌单,
✅,DELETE,/songList/delete,删除歌单,
✅,GET,/songList,获取所有歌单,支持分页
✅,GET,/songList/likeTitle/detail,根据歌单标题模糊查询,
✅,GET,/songList/style/detail,根据歌单风格模糊查询,替代原 Tag 系统
✅,POST,/songList/update,更新歌单信息,
✅,POST,/songList/img/update,更新歌单图片,

歌单歌曲管理
状态,HTTP 方法,路由 (Path),功能描述,备注
✅,POST,/listSong/add,给歌单添加歌曲,
✅,DELETE,/listSong/delete,删除歌单里的歌曲,
✅,GET,/listSong/detail,获取指定歌单ID的歌曲列表,
✅,POST,/listSong/update,更新歌单里的歌曲信息,(较少使用)

评论模块
状态,HTTP 方法,路由 (Path),功能描述,备注
✅,POST,/comment/add,提交评论,🆕 支持 parent_id (二级评论)
✅,DELETE,/comment/delete,删除评论,
✅,GET,/comment/song/detail,获取指定歌曲ID的评论列表,🆕 需返回树状结构
✅,GET,/comment/songList/detail,获取指定歌单ID的评论列表,🆕 需返回树状结构
✅,POST,/comment/like,评论点赞,快捷接口，同 UserSupport

用户点赞/支持模块
状态,HTTP 方法,路由 (Path),功能描述,备注
✅,GET,/userSupport/test,检查用户是否已点赞某评论,返回 boolean
✅,POST,/userSupport/insert,添加评论点赞,写入 user_support 表
✅,POST,/userSupport/delete,取消评论点赞,

收藏模块
状态,HTTP 方法,路由 (Path),功能描述,备注
✅,POST,/collection/add,添加收藏,支持歌单/单曲
✅,DELETE,/collection/delete,取消收藏,
✅,GET,/collection/status,检查是否已收藏,
✅,GET,/collection/detail,获取指定用户的收藏列表,

社交模块 (Social / Follow)
状态,HTTP 方法,路由 (Path),功能描述,备注
✅,POST,/follow/add,关注用户或歌手,"参数: id, type(0用户/1歌手)"
✅,POST,/follow/delete,取消关注,
✅,GET,/follow/status,查询关注状态,用于前端显示按钮状态
✅,GET,/follow/list,获取我的关注列表,
✅,GET,/follow/fans,获取我的粉丝列表,

历史与统计模块
状态,HTTP 方法,路由 (Path),功能描述,备注
🆕,POST,/history/add,上报播放记录,1.写 play_history 2.异步更 song_stat
🆕,GET,/history/recent,获取最近播放,
🆕,GET,/history/friends,获取好友在听,查询关注人的历史

通知模块
状态,HTTP 方法,路由 (Path),功能描述,备注
🆕,GET,/notify/list,获取通知列表,新歌推送/系统消息
🆕,POST,/notify/read,标记通知已读,
🆕,DELETE,/notify/delete,删除通知,

公共资源与下载
状态,HTTP 方法,路由 (Path),功能描述,备注
✅,GET,/download/{fileName},文件下载,Minio/Local
⬜,GET,/banner/getAllBanner,获取所有轮播图,
⬜,GET,/img/avatorImages/{fileName:.+},获取用户头像,静态资源代理
⬜,GET,/user01/{fileName:.+},获取歌曲文件,静态资源代理