import Foundation

public struct ModerateBindingParameters: Codable {
    public let languageCode: String?
    public let thresholds: ModerateBindingParameters_Thresholds?
    public let samplingInterval: Int?
    public let maxSamples: Int?
    public let onFlagged: ActionOnFlagged?

    public init(
        languageCode: String? = nil,
        thresholds: ModerateBindingParameters_Thresholds? = nil,
        samplingInterval: Int? = nil,
        maxSamples: Int? = nil,
        onFlagged: ActionOnFlagged? = nil
    ) {
        self.languageCode = languageCode
        self.thresholds = thresholds
        self.samplingInterval = samplingInterval
        self.maxSamples = maxSamples
        self.onFlagged = onFlagged
    }

    enum CodingKeys: String, CodingKey {
        case languageCode = "language_code"
        case thresholds
        case samplingInterval = "sampling_interval"
        case maxSamples = "max_samples"
        case onFlagged = "on_flagged"
    }
}
