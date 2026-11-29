
#import <React/RCTEventEmitter.h>

#ifdef RCT_NEW_ARCH_ENABLED
#import "OrluHardwareKeyboardSpec.h"

@interface OrluHardwareKeyboard : RCTEventEmitter <NativeOrluHardwareKeyboardSpec>
#else
#import <React/RCTBridgeModule.h>

@interface OrluHardwareKeyboard : RCTEventEmitter <RCTBridgeModule>
#endif

@end
