/**
 * @description Generates a Go model template for a given package name.
 * @param {string} packageName nome do pacote, ex: settings 
 * @returns {string}
 */
export const genModelTemplate = (packageName) => {
    if (!packageName || typeof packageName !== "string") {
        throw new Error("Invalid package name");
    }

    const sanitizedPackageName = packageName.replace(/[^a-zA-Z0-9_]/g, "_");
    const PascalCasePackageName = sanitizedPackageName.split("_").map((word, index) => {
        return word.charAt(0).toUpperCase() + word.slice(1);
    }).join("");
    
    return `
package ${sanitizedPackageName}

import (
	"github.com/tupi-fintech/yby-go-pkg/crud"
)

type ${PascalCasePackageName} struct {
	crud.BaseOrganizationModel
	${PascalCasePackageName}Data
}

type ${PascalCasePackageName}Data struct {
	Key         string \`json:"key" validate:"required" example:"enabled" gorm:"type:varchar(100);unique;not null"\`
	Value       string \`json:"value" validate:"required" example:"true" gorm:"not null"\`
	Description string \`json:"description" example:"Enable or disable the feature" gorm:"type:varchar(255)"\`
}

func (p *${PascalCasePackageName}Data) ToModel() *${PascalCasePackageName} {
	return &${PascalCasePackageName}{
		${PascalCasePackageName}Data: *p,
	}
}
    `.trim();
}