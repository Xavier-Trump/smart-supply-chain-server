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
