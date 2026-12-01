import Alamofire
import SwiftyJSON

@objc public class GenericClientWrapper: NSObject, NetworkClient {
    let session: Session = Session(serverTrustManager: SessionManager.default.loadCertificates(), redirectHandler: Redirector(behavior: .follow))
    
    private lazy var isolatedSession: Session = {
        let config = URLSessionConfiguration.ephemeral
        config.httpShouldSetCookies = false
        config.httpCookieStorage = nil
        config.urlCredentialStorage = nil
        config.urlCache = nil
        return Session(configuration: config, serverTrustManager: SessionManager.default.loadCertificates(),
                       redirectHandler: Redirector(behavior: .doNotFollow))
    }()

    private func session(for options: [String: Any]) -> Session {
        return options["isolated"] as? Bool == true ? isolatedSession : session
    }

    @objc public func head(url: String, options: Dictionary<String, Any>, resolve: @escaping RCTPromiseResolveBlock, reject: @escaping RCTPromiseRejectBlock) -> Void {
        handleRequest(for: url, withMethod: .head, withSession: session(for: options), withOptions: JSON(options), withResolver: resolve, withRejecter: reject)
    }

    @objc public func get(url: String, options: Dictionary<String, Any>, resolve: @escaping RCTPromiseResolveBlock, reject: @escaping RCTPromiseRejectBlock) -> Void {
        handleRequest(for: url, withMethod: .get, withSession: session(for: options), withOptions: JSON(options), withResolver: resolve, withRejecter: reject)
    }
    
    @objc public func put(url: String, options: Dictionary<String, Any>, resolve: @escaping RCTPromiseResolveBlock, reject: @escaping RCTPromiseRejectBlock) -> Void {
        handleRequest(for: url, withMethod: .put, withSession: session, withOptions: JSON(options), withResolver: resolve, withRejecter: reject)
    }
    
    @objc public func post(url: String, options: Dictionary<String, Any>, resolve: @escaping RCTPromiseResolveBlock, reject: @escaping RCTPromiseRejectBlock) -> Void {
        handleRequest(for: url, withMethod: .post, withSession: session(for: options), withOptions: JSON(options), withResolver: resolve, withRejecter: reject)
    }
    
    @objc public func patch(url: String, options: Dictionary<String, Any>, resolve: @escaping RCTPromiseResolveBlock, reject: @escaping RCTPromiseRejectBlock) -> Void {
        handleRequest(for: url, withMethod: .patch, withSession: session, withOptions: JSON(options), withResolver: resolve, withRejecter: reject)
    }
    
    @objc public func delete(url: String, options: Dictionary<String, Any>, resolve: @escaping RCTPromiseResolveBlock, reject: @escaping RCTPromiseRejectBlock) -> Void {
        handleRequest(for: url, withMethod: .delete, withSession: session, withOptions: JSON(options), withResolver: resolve, withRejecter: reject)
    }
}
