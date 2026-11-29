package com.orlu.hardware.keyboard

import com.facebook.react.bridge.ReactApplicationContext
import com.orlu.hardwarekeyboard.NativeOrluHardwareKeyboardSpec

class OrluHardwareKeyboardModule(context: ReactApplicationContext) : NativeOrluHardwareKeyboardSpec(context) {
    private val impl = OrluHardwareKeyboardImpl(context)

    override fun addListener(eventType: String?) {
        // Keep: Required for RN built in Event Emitter Calls
    }

    override fun removeListeners(count: Double) {
        // Keep: Required for RN built in Event Emitter Calls
    }
}
