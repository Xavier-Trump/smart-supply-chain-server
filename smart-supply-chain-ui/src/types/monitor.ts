/** 登录日志 */
export interface LoginLog {
  infoId: number
  userName: string
  ipaddr: string
  loginLocation: string
  browser: string
  os: string
  status: string
  msg: string
  loginTime: string
}

/** 操作日志，列表同时返回详情所需的请求和响应信息 */
export interface OperationLog {
  operId: number
  title: string
  businessType: number
  method: string
  requestMethod: string
  operName: string
  deptName: string
  operUrl: string
  operIp: string
  operLocation: string
  operParam: string
  jsonResult: string
  status: number
  errorMsg: string
  operTime: string
  costTime: number
}

/** 在线会话，同一用户可以同时登录多个终端 */
export interface OnlineUser {
  tokenId: string
  userName: string
  deptName: string
  ipaddr: string
  loginLocation: string
  browser: string
  os: string
  loginTime: number | string
}

/** 服务器 CPU 快照，usage 为 0–100 的百分比 */
export interface ServerCpuInfo {
  cores: number
  usage: number
}

/** 服务器内存快照，容量单位为字节，usage 为 0–100 的百分比 */
export interface ServerMemoryInfo {
  total: number
  used: number
  usage: number
}

/** 磁盘挂载点快照，容量单位为字节，usage 为 0–100 的百分比 */
export interface ServerDiskInfo {
  path: string
  fsType: string
  total: number
  used: number
  usage: number
}

/** Go 运行时快照，heapAlloc 单位为字节，uptime 单位为秒 */
export interface ServerRuntimeInfo {
  version: string
  os: string
  arch: string
  goroutines: number
  heapAlloc: number
  uptime: number
}

/** GET /monitor/server 返回的服务器监控快照 */
export interface ServerInfo {
  cpu: ServerCpuInfo
  memory: ServerMemoryInfo
  disks: ServerDiskInfo[]
  runtime: ServerRuntimeInfo
}
