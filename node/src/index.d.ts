/**
 * store-gateway-node 类型声明（手写，与 src/index.js 的 module.exports 一一对应）。
 *
 * 口径：三皮开关与 http/grpc 子配置是开放形状（按 opts 原样透传给各皮），
 * 故以索引签名承接；serve 的返回契约按实现给出具体形状。
 */

/** 单皮开关（enabled 缺省 false，其余键原样透传给该皮） */
export interface SkinSwitch {
  enabled: boolean
  [key: string]: any
}

/** 三皮开关 + mounts 挂载函数表（四项全关且无 mounts ⇒ ERR_NO_SKIN） */
export interface SkinSwitches {
  rest: SkinSwitch
  graphql: SkinSwitch
  grpc: SkinSwitch
  mounts: Array<(...args: any[]) => any>
}

/** 解析皮肤开关（rest / graphql / grpc 默认关；mounts 缺省空表） */
export function readSkins(opts?: any): SkinSwitches

/** 按开关装配各皮并合成 http 处理链（返回装配结果，含 app） */
export function assembleHttp(store: any, skins: SkinSwitches): Promise<any>

/** serve 返回句柄：地址、可选的 grpc 端口、编程式重装配与关闭 */
export interface ServeHandle {
  http: { url: string }
  grpc: { port: number } | null
  /** 编程式重装配（等同 POST /-/reload），返回本次暴露的资源数 */
  reload: () => Promise<any>
  close: () => Promise<void>
}

/** 起服务：解析开关 → 装配 http（+ 可选 grpc）→ 监听 → 返回句柄 */
export function serve(store: any, opts?: any): Promise<ServeHandle>
