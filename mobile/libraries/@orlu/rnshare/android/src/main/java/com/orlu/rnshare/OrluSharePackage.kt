package com.orlu.rnshare

import com.facebook.react.TurboReactPackage
import com.facebook.react.bridge.NativeModule
import com.facebook.react.bridge.ReactApplicationContext
import com.facebook.react.module.model.ReactModuleInfo
import com.facebook.react.module.model.ReactModuleInfoProvider

class OrluSharePackage : TurboReactPackage() {
  override fun getModule(name: String, reactContext: ReactApplicationContext): NativeModule? {
    return if (name == OrluShareImpl.NAME) {
      OrluShareModule(reactContext)
    } else {
      null
    }
  }
  
  override fun getReactModuleInfoProvider() = ReactModuleInfoProvider {
    mapOf(
      OrluShareImpl.NAME to ReactModuleInfo(
        name = OrluShareImpl.NAME,
        className = OrluShareImpl.NAME,
        canOverrideExistingModule = false,
        needsEagerInit = false,
        hasConstants = false,
        isCxxModule = false,
        isTurboModule = BuildConfig.IS_NEW_ARCHITECTURE_ENABLED
      )
    )
  }
}
