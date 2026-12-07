// The generated bindings return Wails' CancellablePromise; a plain Promise is
// all the components need, so tests cast their mocked return values.
export const resolved = <T>(value: T) => Promise.resolve(value) as never
export const rejected = (error: Error) => Promise.reject(error) as never
