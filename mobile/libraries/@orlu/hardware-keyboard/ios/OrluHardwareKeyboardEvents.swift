import Foundation

@objc public protocol OrluHardwareKeyboardDelegate {
    func sendEvent(name: String, result: Dictionary<String, String>)
}

extension OrluHardwareKeyboardWrapper {
    enum Event: String, CaseIterable {
        case mmHardwareKeyboardEvent
    }
    
    @objc public static var supportedEvents: [String] {
        return Event.allCases.map(\.rawValue)
    }
}
