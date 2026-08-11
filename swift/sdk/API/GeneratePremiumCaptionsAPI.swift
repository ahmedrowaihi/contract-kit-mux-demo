import Foundation

public protocol GeneratePremiumCaptionsAPI {
    /// POST /robots/v0/jobs/generate-premium-captions
    func createGeneratePremiumCaptionsJob(
        body: CreateGeneratePremiumCaptionsJobRequest,
        options: RequestOptions
    ) async throws -> GeneratePremiumCaptionsJobResponse

    /// POST /robots/v0/jobs/generate-premium-captions
    func createGeneratePremiumCaptionsJobWithResponse(
        body: CreateGeneratePremiumCaptionsJobRequest,
        options: RequestOptions
    ) async throws -> (GeneratePremiumCaptionsJobResponse, HTTPURLResponse)

    /// GET /robots/v0/jobs/generate-premium-captions/{JOB_ID}
    func getGeneratePremiumCaptionsJob(
        JOBID: String,
        options: RequestOptions
    ) async throws -> GeneratePremiumCaptionsJobResponse

    /// GET /robots/v0/jobs/generate-premium-captions/{JOB_ID}
    func getGeneratePremiumCaptionsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ) async throws -> (GeneratePremiumCaptionsJobResponse, HTTPURLResponse)
}
