import Foundation

public struct WhoAmIResponse_Data: Codable {
    public let permissions: [String]
    public let organizationName: String
    public let organizationId: String
    public let environmentType: String
    public let environmentName: String
    public let environmentId: String
    public let accessTokenName: String

    public init(
        permissions: [String],
        organizationName: String,
        organizationId: String,
        environmentType: String,
        environmentName: String,
        environmentId: String,
        accessTokenName: String
    ) {
        self.permissions = permissions
        self.organizationName = organizationName
        self.organizationId = organizationId
        self.environmentType = environmentType
        self.environmentName = environmentName
        self.environmentId = environmentId
        self.accessTokenName = accessTokenName
    }

    enum CodingKeys: String, CodingKey {
        case permissions
        case organizationName = "organization_name"
        case organizationId = "organization_id"
        case environmentType = "environment_type"
        case environmentName = "environment_name"
        case environmentId = "environment_id"
        case accessTokenName = "access_token_name"
    }
}
