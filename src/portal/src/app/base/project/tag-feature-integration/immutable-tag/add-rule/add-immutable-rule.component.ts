// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
import {
    Component,
    Output,
    EventEmitter,
    ViewChild,
    Input,
} from '@angular/core';
import {
    displayPattern,
    hasPattern,
    prepareRulePatterns,
    sameSelector,
    setPattern,
    setRegex,
    ImmutableRetentionRule,
    RuleMetadate,
} from '../../tag-retention/retention';
import { ImmutableTagService } from '../immutable-tag.service';
import { compareValue } from '../../../../../shared/units/utils';
import { InlineAlertComponent } from '../../../../../shared/components/inline-alert/inline-alert.component';

const EXISTING_RULE = 'TAG_RETENTION.EXISTING_RULE';
const INVALID_RULE = 'TAG_RETENTION.INVALID_RULE';
@Component({
    selector: 'app-add-immutable-rule',
    templateUrl: './add-immutable-rule.component.html',
    styleUrls: ['./add-immutable-rule.component.scss'],
    standalone: false,
})
export class AddImmutableRuleComponent {
    addRuleOpened: boolean = false;
    @Output() clickAdd = new EventEmitter<ImmutableRetentionRule>();
    @Input() rules: ImmutableRetentionRule[];
    @Input() projectId: number;
    metadata: RuleMetadate = new RuleMetadate();
    rule: ImmutableRetentionRule;
    isAdd: boolean = true;
    editRuleOrigin: ImmutableRetentionRule;
    onGoing: boolean = false;
    @ViewChild(InlineAlertComponent) inlineAlert: InlineAlertComponent;
    constructor(private immutableTagService: ImmutableTagService) {
        this.rule = new ImmutableRetentionRule(this.projectId);
    }

    setRegex = setRegex;

    get repoSelect() {
        if (
            this.rule &&
            this.rule.scope_selectors &&
            this.rule.scope_selectors.repository[0]
        ) {
            return this.rule.scope_selectors.repository[0].decoration;
        }
        return '';
    }

    set repoSelect(repoSelect) {
        if (
            this.rule &&
            this.rule.scope_selectors &&
            this.rule.scope_selectors.repository[0]
        ) {
            this.rule.scope_selectors.repository[0].decoration = repoSelect;
        }
    }

    set repositories(value: string) {
        setPattern(this.rule?.scope_selectors?.repository?.[0], value);
    }

    get repositories(): string {
        return displayPattern(this.rule?.scope_selectors?.repository?.[0]);
    }

    get tagsSelect() {
        if (
            this.rule &&
            this.rule.tag_selectors &&
            this.rule.tag_selectors[0]
        ) {
            return this.rule.tag_selectors[0].decoration;
        }
        return '';
    }

    set tagsSelect(tagsSelect) {
        if (
            this.rule &&
            this.rule.tag_selectors &&
            this.rule.tag_selectors[0]
        ) {
            this.rule.tag_selectors[0].decoration = tagsSelect;
        }
    }

    set tagsInput(value: string) {
        setPattern(this.rule?.tag_selectors?.[0], value);
    }

    get tagsInput(): string {
        return displayPattern(this.rule?.tag_selectors?.[0]);
    }

    canNotAdd(): boolean {
        if (this.onGoing) {
            return true;
        }
        if (!this.isAdd && compareValue(this.editRuleOrigin, this.rule)) {
            return true;
        }
        return (
            !hasPattern(this.rule?.scope_selectors?.repository?.[0]) ||
            !hasPattern(this.rule?.tag_selectors?.[0])
        );
    }

    open() {
        this.addRuleOpened = true;
        this.inlineAlert.alertClose = true;
        this.onGoing = false;
    }

    close() {
        this.addRuleOpened = false;
    }

    cancel() {
        this.close();
    }

    add() {
        if (!prepareRulePatterns(this.rule)) {
            this.inlineAlert.showInlineError(INVALID_RULE);
            return;
        }
        if (this.isExistingRule()) {
            this.inlineAlert.showInlineError(EXISTING_RULE);
            return;
        }
        this.clickAdd.emit(this.rule);
    }
    isExistingRule(): boolean {
        if (this.rules && this.rules.length > 0) {
            for (let i = 0; i < this.rules.length; i++) {
                if (this.isSameRule(this.rules[i])) {
                    return true;
                }
            }
        }
        return false;
    }
    isSameRule(rule: ImmutableRetentionRule): boolean {
        return (
            sameSelector(
                this.rule.scope_selectors.repository[0],
                rule.scope_selectors.repository[0]
            ) && sameSelector(this.rule.tag_selectors[0], rule.tag_selectors[0])
        );
    }

    getI18nKey(str: string) {
        return this.immutableTagService.getI18nKey(str);
    }
}
