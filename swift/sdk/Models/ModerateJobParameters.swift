import Foundation

public struct ModerateJobParameters: Codable {
    public let assetId: String
    public let languageCode: String?
    public let thresholds: ModerateJobParameters_Thresholds?
    public let samplingInterval: Int?
    public let maxSamples: Int?
    public let onFlagged: ActionOnFlagged?

    public init(
        assetId: String,
        languageCode: String? = nil,
        thresholds: ModerateJobParameters_Thresholds? = nil,
        samplingInterval: Int? = nil,
        maxSamples: Int? = nil,
        onFlagged: ActionOnFlagged? = nil
    ) {
        self.assetId = assetId
        self.languageCode = languageCode
        self.thresholds = thresholds
        self.samplingInterval = samplingInterval
        self.maxSamples = maxSamples
        self.onFlagged = onFlagged
    }

    enum CodingKeys: String, CodingKey {
        case assetId = "asset_id"
        case languageCode = "language_code"
        case thresholds
        case samplingInterval = "sampling_interval"
        case maxSamples = "max_samples"
        case onFlagged = "on_flagged"
    }
}
