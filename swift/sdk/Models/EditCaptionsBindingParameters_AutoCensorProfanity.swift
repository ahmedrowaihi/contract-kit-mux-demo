import Foundation

public struct EditCaptionsBindingParameters_AutoCensorProfanity: Codable {
    public let detectionMethod: EditCaptionsBindingParameters_AutoCensorProfanity_DetectionMethod?
    public let mode: EditCaptionsBindingParameters_AutoCensorProfanity_Mode?
    public let alwaysCensor: [String]?
    public let neverCensor: [String]?

    public init(
        detectionMethod: EditCaptionsBindingParameters_AutoCensorProfanity_DetectionMethod? = nil,
        mode: EditCaptionsBindingParameters_AutoCensorProfanity_Mode? = nil,
        alwaysCensor: [String]? = nil,
        neverCensor: [String]? = nil
    ) {
        self.detectionMethod = detectionMethod
        self.mode = mode
        self.alwaysCensor = alwaysCensor
        self.neverCensor = neverCensor
    }

    enum CodingKeys: String, CodingKey {
        case detectionMethod = "detection_method"
        case mode
        case alwaysCensor = "always_censor"
        case neverCensor = "never_censor"
    }
}
