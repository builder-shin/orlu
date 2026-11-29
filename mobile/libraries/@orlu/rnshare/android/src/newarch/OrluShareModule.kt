package com.orlu.rnshare

import com.facebook.react.bridge.Promise
import com.facebook.react.bridge.ReactApplicationContext
import com.facebook.react.bridge.ReadableMap

class OrluShareModule(private val reactContext: ReactApplicationContext) : NativeOrluShareSpec(reactContext) {
    private var implementation = OrluShareImpl(reactContext)

    override fun getCurrentActivityName(): String = implementation.getCurrentActivityName()

    override fun clear() {
        implementation.clear()
    }

    override fun close(data: ReadableMap?) {
        implementation.close(data)
    }

    override fun getSharedData(promise: Promise?) {
        implementation.getSharedData(promise)
    }
}
