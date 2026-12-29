    ask: name => guard(() => e[name](handle)),
    give(name, data, ...rest) {
      return guard(() => {
        ensurePlane(planes.input, Math.max(data.length, 1))
        new Uint8Array(e.memory.buffer, planes.input.ptr, data.length).set(data)
        return !!e[name](handle, ...rest, planes.input.ptr, data.length)
      })
    },
    take(name) {
      return guard(() => {
        ensurePlane(planes.input, 1024)
        let n = e[name](handle, planes.input.ptr, planes.input.cap) >>> 0
        if (n > planes.input.cap) {
          ensurePlane(planes.input, n)
          n = e[name](handle, planes.input.ptr, planes.input.cap) >>> 0
        }
        return new Uint8Array(e.memory.buffer, planes.input.ptr, n).slice()
      })
    },
