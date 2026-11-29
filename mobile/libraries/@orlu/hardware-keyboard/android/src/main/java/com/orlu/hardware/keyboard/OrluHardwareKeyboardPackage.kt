package com.orlu.hardware.keyboard

import com.facebook.react.TurboReactPackage
import com.facebook.react.bridge.NativeModule
import com.facebook.react.bridge.ReactApplicationContext
import com.facebook.react.module.model.ReactModuleInfo
import com.facebook.react.module.model.ReactModuleInfoProvider

class OrluHardwareKeyboardPackage : TurboReactPackage() {
    override fun getModule(name: String, reactContext: ReactApplicationContext): NativeModule? {
        return if (name == OrluHardwareKeyboardImpl.NAME) {
            OrluHardwareKeyboardModule(reactContext)
        } else {
            null
        }
    }

    override fun getReactModuleInfoProvider() = ReactModuleInfoProvider {
        mapOf(
                OrluHardwareKeyboardImpl.NAME to ReactModuleInfo(
                    name = OrluHardwareKeyboardImpl.NAME,
                    className = OrluHardwareKeyboardImpl.NAME,
                    canOverrideExistingModule = false,
                    needsEagerInit = false,
                    hasConstants = false,
                    isCxxModule = false,
                    isTurboModule = BuildConfig.IS_NEW_ARCHITECTURE_ENABLED
                )
        )
    }
}
