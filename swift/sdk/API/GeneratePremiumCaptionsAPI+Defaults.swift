import Foundation

public extension GeneratePremiumCaptionsAPI {
    /// POST /robots/v0/jobs/generate-premium-captions
    func createGeneratePremiumCaptionsJob(
        body: CreateGeneratePremiumCaptionsJobRequest
    ) async throws -> GeneratePremiumCaptionsJobResponse {
        return try await self.createGeneratePremiumCaptionsJob(body: body, options: RequestOptions())
    }

    /// POST /robots/v0/jobs/generate-premium-captions
    func createGeneratePremiumCaptionsJobWithResponse(
        body: CreateGeneratePremiumCaptionsJobRequest
    ) async throws -> (GeneratePremiumCaptionsJobResponse, HTTPURLResponse) {
        return try await self.createGeneratePremiumCaptionsJobWithResponse(body: body, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/generate-premium-captions/{JOB_ID}
    func getGeneratePremiumCaptionsJob(
        JOBID: String
    ) async throws -> GeneratePremiumCaptionsJobResponse {
        return try await self.getGeneratePremiumCaptionsJob(JOBID: JOBID, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/generate-premium-captions/{JOB_ID}
    func getGeneratePremiumCaptionsJobWithResponse(
        JOBID: String
    ) async throws -> (GeneratePremiumCaptionsJobResponse, HTTPURLResponse) {
        return try await self.getGeneratePremiumCaptionsJobWithResponse(JOBID: JOBID, options: RequestOptions())
    }
}
