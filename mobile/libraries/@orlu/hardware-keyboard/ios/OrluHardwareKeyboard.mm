#import "OrluHardwareKeyboard.h"

#if __has_include("orlu_hardware_keyboard-Swift.h")
#import "orlu_hardware_keyboard-Swift.h"
#else
#import <orlu_hardware_keyboard/orlu_hardware_keyboard-Swift.h>
#endif

@interface OrluHardwareKeyboard () <OrluHardwareKeyboardDelegate>
@end

@implementation OrluHardwareKeyboard {
    OrluHardwareKeyboardWrapper *wrapper;
    bool hasListeners;
}

-(instancetype) init {
    self = [super init];
    if (self) {
        OrluHardwareKeyboardWrapper.delegate = self;
    }
    
    return self;
}

-(void)startObserving {
    hasListeners = YES;
}

// Will be called when this module's last listener is removed, or on dealloc.
-(void)stopObserving {
    hasListeners = NO;
}

RCT_EXPORT_MODULE(OrluHardwareKeyboard)

// Don't compile this code when we build for the old architecture.
#ifdef RCT_NEW_ARCH_ENABLED
- (std::shared_ptr<facebook::react::TurboModule>)getTurboModule:
    (const facebook::react::ObjCTurboModule::InitParams &)params
{
    return std::make_shared<facebook::react::NativeOrluHardwareKeyboardSpecJSI>(params);
}
#endif

- (void)sendEventWithName:(NSString * _Nonnull)name result:(NSDictionary<NSString *,NSString *> * _Nonnull)result {
    if (hasListeners) {
        [self sendEventWithName:name body:result];
    }
}

-(NSArray<NSString *>*)supportedEvents {
    return [OrluHardwareKeyboardWrapper supportedEvents];
}

-(BOOL)requiresMainQueueSetup {
    return NO;
}

@end
